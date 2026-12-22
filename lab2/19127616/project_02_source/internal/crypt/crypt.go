// Package crypt runs only in the client. All cryptographic primitives are
// provided by the Go standard library or CIRCL.
package crypt

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"

	"github.com/cloudflare/circl/hpke"
	"lab2notes/internal/protocol"
)

const KeySize = 32

const kem = hpke.KEM_X25519_HKDF_SHA256

var sharingSuite = hpke.NewSuite(kem, hpke.KDF_HKDF_SHA256, hpke.AEAD_AES256GCM)

func NewIdentity() ([]byte, error) {
	_, private, err := kem.Scheme().GenerateKeyPair()
	if err != nil {
		return nil, err
	}
	return private.MarshalBinary()
}

func PublicKey(identity []byte) ([]byte, error) {
	private, err := kem.Scheme().UnmarshalBinaryPrivateKey(identity)
	if err != nil {
		return nil, err
	}
	return private.Public().MarshalBinary()
}

func aead(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(block)
}

func metadata(info any) []byte {
	// Callers pass only fixed structs containing strings and integer fields.
	aad, err := json.Marshal(info)
	if err != nil {
		panic(err)
	}
	return aad
}

func SealNote(vault []byte, info protocol.NoteInfo, plaintext []byte) (protocol.Note, error) {
	note := protocol.Note{NoteInfo: info}
	key := protocol.RandomBytes(KeySize)
	defer clear(key)
	wrapper, err := aead(vault)
	if err != nil {
		return note, err
	}
	content, err := aead(key)
	if err != nil {
		return note, err
	}
	aad := metadata(info)
	note.WrappedKey = wrapper.Seal(nil, nil, key, aad)
	note.Ciphertext = content.Seal(nil, nil, plaintext, aad)
	return note, nil
}

func OpenNote(vault []byte, note protocol.Note) ([]byte, error) {
	wrapper, err := aead(vault)
	if err != nil {
		return nil, err
	}
	aad := metadata(note.NoteInfo)
	key, err := wrapper.Open(nil, nil, note.WrappedKey, aad)
	if err != nil {
		return nil, err
	}
	defer clear(key)
	content, err := aead(key)
	if err != nil {
		return nil, err
	}
	return content.Open(nil, nil, note.Ciphertext, aad)
}

func SealShare(identity, recipientPublic []byte, info protocol.ShareInfo, plaintext []byte) (protocol.Share, error) {
	share := protocol.Share{ShareInfo: info}
	private, err := kem.Scheme().UnmarshalBinaryPrivateKey(identity)
	if err != nil {
		return share, err
	}
	recipient, err := kem.Scheme().UnmarshalBinaryPublicKey(recipientPublic)
	if err != nil {
		return share, err
	}
	sender, err := sharingSuite.NewSender(recipient, []byte("lab2notes/share/v1"))
	if err != nil {
		return share, err
	}
	encapsulation, sealer, err := sender.SetupAuth(rand.Reader, private)
	if err != nil {
		return share, err
	}
	share.Encapsulation = encapsulation
	share.Ciphertext, err = sealer.Seal(plaintext, metadata(info))
	return share, err
}

func OpenShare(identity, senderPublic []byte, share protocol.Share) ([]byte, error) {
	private, err := kem.Scheme().UnmarshalBinaryPrivateKey(identity)
	if err != nil {
		return nil, err
	}
	sender, err := kem.Scheme().UnmarshalBinaryPublicKey(senderPublic)
	if err != nil {
		return nil, err
	}
	receiver, err := sharingSuite.NewReceiver(private, []byte("lab2notes/share/v1"))
	if err != nil {
		return nil, err
	}
	opener, err := receiver.SetupAuth(share.Encapsulation, sender)
	if err != nil {
		return nil, err
	}
	return opener.Open(share.Ciphertext, metadata(share.ShareInfo))
}
