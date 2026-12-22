#ifndef BIG_UINT_H
#define BIG_UINT_H

#include <cstddef>
#include <cstdint>
#include <iosfwd>
#include <vector>
using namespace std;

class BigUInt
{
public:
    explicit BigUInt(size_t words, uint32_t value = 0);
    size_t words() const;
    size_t bit_length() const;
    bool bit(size_t index) const;
    void set_bit(size_t index);
    void shift_right();
    uint32_t remainder(uint32_t divisor) const;
    bool operator==(const BigUInt &other) const;
    bool operator<(const BigUInt &other) const;
    BigUInt operator+(const BigUInt &other) const;
    BigUInt operator-(const BigUInt &other) const;

    friend ostream &operator<<(ostream &out, const BigUInt &value);
    friend class Montgomery;
    friend BigUInt random_bits(struct prng_ctx *rng, size_t words, size_t bits);

private:
    // Mỗi phần tử giữ 32 bit. digits[0] là phần thấp nhất của số.
    // Hai số đem cộng, trừ hoặc so sánh cần có cùng số phần tử.
    vector<uint32_t> digits;
    uint32_t add(const BigUInt &other);
    void subtract(const BigUInt &other);
};

class Montgomery
{
public:
    // Cách nhân này dùng được khi mô-đun là số lẻ lớn hơn 1.
    explicit Montgomery(const BigUInt &modulus);
    BigUInt encode(const BigUInt &value);
    BigUInt decode(const BigUInt &value);
    BigUInt power(const BigUInt &encoded_base, const BigUInt &exponent);
    const BigUInt &one() const;

private:
    BigUInt multiply(const BigUInt &a, const BigUInt &b);
    BigUInt modulus;
    BigUInt normal_one;
    BigUInt encoded_one;
    BigUInt r_squared;
    uint32_t negative_inverse;
    vector<uint32_t> temp;
};

#endif
