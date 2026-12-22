#ifndef LAB01_DH_H
#define LAB01_DH_H

#include "big_uint.h"
#include "prng.h"
using namespace std;

constexpr size_t min_prime_bits = 512;
constexpr size_t max_prime_bits = 4096;

// Tính base^exponent mod modulus.
BigUInt modular_exponentiation(const BigUInt &base, const BigUInt &exponent, const BigUInt &modulus);

// Sinh p sao cho cả p và (p - 1) / 2 đều qua kiểm tra Miller-Rabin.
BigUInt generate_safe_prime(prng_ctx *rng, size_t bits = min_prime_bits);

// Lấy khóa riêng trong đoạn [2, p - 2].
BigUInt generate_private_key(prng_ctx *rng, const BigUInt &p);

// Hàm này dùng với safe prime p > 3.
BigUInt find_generator(const BigUInt &p);

#endif
