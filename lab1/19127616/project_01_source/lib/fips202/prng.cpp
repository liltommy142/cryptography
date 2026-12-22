#include "prng.h"
#include <stdexcept>

#if defined(_WIN32)
#include <limits.h>
#include <windows.h>
#include <bcrypt.h>
#elif defined(__APPLE__)
#include <stdlib.h>
#else
#include <errno.h>
#include <sys/random.h>
#endif

void randombytes(uint8_t *out, size_t outlen)
{
#if defined(__APPLE__)
    arc4random_buf(out, outlen);
#else
    while (outlen > 0)
    {
#if defined(_WIN32)
        const auto count = static_cast<ULONG>(outlen > ULONG_MAX ? ULONG_MAX : outlen);
        if (BCryptGenRandom(nullptr, out, count, BCRYPT_USE_SYSTEM_PREFERRED_RNG) < 0)
            throw std::runtime_error("BCryptGenRandom failed");
#else
        const auto count = getrandom(out, outlen, 0);
        if (count < 0 && errno == EINTR)
            continue;
        if (count <= 0)
            throw std::runtime_error("getrandom failed");
#endif
        out += count;
        outlen -= count;
    }
#endif
}

void prng_seed(prng_ctx *ctx, const uint8_t *seed, size_t seedlen)
{
    shake128_init(&ctx->sponge);
    shake128_absorb(&ctx->sponge, seed, seedlen);
    shake128_finalize(&ctx->sponge);
}

uint16_t prng_next_u16(prng_ctx *ctx)
{
    uint8_t buf[2];
    shake128_squeeze(buf, sizeof(buf), &ctx->sponge);
    return (uint16_t)buf[0] | (uint16_t)(buf[1] << 8);
}

uint32_t prng_next_u32(prng_ctx *ctx)
{
    uint8_t buf[4];
    shake128_squeeze(buf, sizeof(buf), &ctx->sponge);
    return uint32_t{buf[0]} | (uint32_t{buf[1]} << 8) |
           (uint32_t{buf[2]} << 16) | (uint32_t{buf[3]} << 24);
}

uint64_t prng_next_u64(prng_ctx *ctx)
{
    uint8_t buf[8];
    shake128_squeeze(buf, sizeof(buf), &ctx->sponge);
    uint64_t ret = 0;
    for (size_t i = 0; i < 8; i++)
    {
        ret |= (uint64_t)buf[i] << (8 * i);
    }
    return ret;
}
