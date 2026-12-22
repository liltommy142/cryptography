#include "big_uint.h"

#include <cassert>
#include <iomanip>
#include <ostream>
#include <stdexcept>
using namespace std;

BigUInt::BigUInt(size_t words, uint32_t value) : digits(words, 0)
{
    if (words == 0)
    {
        throw invalid_argument("BigUInt needs at least one word");
    }
    digits[0] = value;
}

size_t BigUInt::words() const
{
    return digits.size();
}

size_t BigUInt::bit_length() const
{
    // Tìm phần tử khác 0 đầu tiên, tính từ bên cao xuống.
    for (size_t i = words(); i > 0; i--)
    {
        size_t index = i - 1;
        uint32_t word = digits[index];
        if (word != 0)
        {
            size_t bits = 32 * index;
            while (word != 0)
            {
                bits++;
                word >>= 1;
            }
            return bits;
        }
    }
    return 0;
}

bool BigUInt::bit(size_t index) const
{
    size_t word_index = index / 32;
    size_t bit_index = index % 32;
    return ((digits.at(word_index) >> bit_index) & 1u) != 0;
}

void BigUInt::set_bit(size_t index)
{
    size_t word_index = index / 32;
    size_t bit_index = index % 32;
    digits.at(word_index) |= uint32_t(1) << bit_index;
}

void BigUInt::shift_right()
{
    uint32_t carry = 0;
    for (size_t i = words(); i > 0; i--)
    {
        size_t index = i - 1;
        // Bit cuối của phần tử này sẽ chuyển sang phần tử liền dưới.
        uint32_t next_carry = (digits[index] & 1u) << 31;
        digits[index] = (digits[index] >> 1) | carry;
        carry = next_carry;
    }
}

uint32_t BigUInt::remainder(uint32_t divisor) const
{
    if (divisor == 0)
    {
        throw invalid_argument("divisor cannot be zero");
    }
    uint64_t rem = 0;
    for (size_t i = words(); i > 0; i--)
    {
        rem = ((rem << 32) | digits[i - 1]) % divisor;
    }
    return static_cast<uint32_t>(rem);
}

bool BigUInt::operator==(const BigUInt &other) const
{
    return digits == other.digits;
}

bool BigUInt::operator<(const BigUInt &other) const
{
    if (words() != other.words())
    {
        throw invalid_argument("BigUInt widths must match");
    }

    // So sánh phần cao trước. Gặp chỗ khác nhau thì biết số nào nhỏ hơn.
    for (size_t i = words(); i > 0; i--)
    {
        size_t index = i - 1;
        if (digits[index] < other.digits[index])
        {
            return true;
        }
        if (digits[index] > other.digits[index])
        {
            return false;
        }
    }
    return false;
}

uint32_t BigUInt::add(const BigUInt &other)
{
    assert(words() == other.words());
    uint64_t carry = 0;
    for (size_t i = 0; i < words(); ++i)
    {
        // Dùng 64 bit để giữ cả phần tổng và phần nhớ.
        uint64_t sum = static_cast<uint64_t>(digits[i]) + other.digits[i] + carry;
        digits[i] = static_cast<uint32_t>(sum);
        carry = sum >> 32;
    }
    return static_cast<uint32_t>(carry);
}

void BigUInt::subtract(const BigUInt &other)
{
    assert(words() == other.words());
    uint64_t borrow = 0;
    for (size_t i = 0; i < words(); ++i)
    {
        uint64_t value = static_cast<uint64_t>(other.digits[i]) + borrow;
        borrow = digits[i] < value;
        digits[i] = static_cast<uint32_t>(digits[i] - value);
    }
}

BigUInt BigUInt::operator+(const BigUInt &other) const
{
    if (words() != other.words())
    {
        throw invalid_argument("BigUInt widths must match");
    }
    BigUInt result = *this;
    uint32_t carry = result.add(other);
    if (carry != 0)
    {
        throw overflow_error("BigUInt addition overflow");
    }
    return result;
}

BigUInt BigUInt::operator-(const BigUInt &other) const
{
    if (*this < other)
    {
        throw underflow_error("BigUInt subtraction underflow");
    }
    BigUInt result = *this;
    result.subtract(other);
    return result;
}

ostream &operator<<(ostream &out, const BigUInt &value)
{
    ios::fmtflags old_flags = out.flags();
    char old_fill = out.fill();
    size_t count = (value.bit_length() + 31) / 32;
    out << "0x" << hex;
    if (count == 0)
    {
        out << '0';
    }
    else
    {
        out << value.digits[count - 1] << setfill('0');
        // Các phần tử còn lại phải đủ 8 chữ số hex, kể cả số 0 ở đầu.
        for (size_t i = count - 1; i > 0; i--)
        {
            out << setw(8) << value.digits[i - 1];
        }
    }
    out.flags(old_flags);
    out.fill(old_fill);
    return out;
}

Montgomery::Montgomery(const BigUInt &mod)
    : modulus(mod), normal_one(mod.words(), 1), encoded_one(normal_one),
      r_squared(mod.words()), negative_inverse(1), temp(2 * mod.words() + 1)
{
    if (!mod.bit(0) || !(normal_one < mod))
    {
        throw invalid_argument("Montgomery modulus must be odd and greater than 1");
    }

    // Tính -m^(-1) theo modulo 2^32 để dùng trong phép nhân Montgomery.
    // Công thức Newton cho thêm gấp đôi số bit đúng sau mỗi lần lặp.
    for (unsigned i = 0; i < 5; ++i)
    {
        negative_inverse *= 2u - mod.digits[0] * negative_inverse;
    }
    negative_inverse = 0u - negative_inverse;

    // Với R = 2^(32 * số phần tử), cần chuẩn bị R mod m và R^2 mod m.
    // Bắt đầu từ 1 rồi nhân đôi theo modulo m.
    size_t radix_bits = 32 * mod.words();
    BigUInt power = normal_one;
    for (size_t i = 0; i < 2 * radix_bits; ++i)
    {
        uint32_t carry = power.add(power);
        if (carry || !(power < modulus))
        {
            power.subtract(modulus);
        }
        if (i + 1 == radix_bits)
        {
            encoded_one = power;
        }
    }
    r_squared = power;
}

BigUInt Montgomery::multiply(const BigUInt &a, const BigUInt &b)
{
    size_t n = modulus.words();
    for (size_t i = 0; i < temp.size(); i++)
    {
        temp[i] = 0;
    }

    // Nhân từng cặp phần tử giống cách nhân tay, nhưng cơ số là 2^32.
    for (size_t i = 0; i < n; ++i)
    {
        uint64_t carry = 0;
        for (size_t j = 0; j < n; ++j)
        {
            uint64_t sum = static_cast<uint64_t>(a.digits[i]) * b.digits[j] + temp[i + j] + carry;
            temp[i + j] = static_cast<uint32_t>(sum);
            carry = sum >> 32;
        }
        temp[i + n] = static_cast<uint32_t>(carry);
    }

    // Cộng thêm bội của m để lần lượt đưa n phần tử thấp về 0.
    // Sau đó bỏ n phần tử này, tương đương chia cho R.
    for (size_t i = 0; i < n; ++i)
    {
        uint32_t factor = temp[i] * negative_inverse;
        uint64_t carry = 0;
        for (size_t j = 0; j < n; ++j)
        {
            uint64_t sum = static_cast<uint64_t>(factor) * modulus.digits[j] + temp[i + j] + carry;
            temp[i + j] = static_cast<uint32_t>(sum);
            carry = sum >> 32;
        }
        for (size_t j = i + n; carry != 0; ++j)
        {
            uint64_t sum = static_cast<uint64_t>(temp[j]) + carry;
            temp[j] = static_cast<uint32_t>(sum);
            carry = sum >> 32;
        }
    }

    BigUInt result(n);
    for (size_t i = 0; i < n; i++)
    {
        result.digits[i] = temp[i + n];
    }
    if (temp[2 * n] != 0 || !(result < modulus))
    {
        result.subtract(modulus);
    }
    return result;
}

BigUInt Montgomery::encode(const BigUInt &value)
{
    if (value.words() != modulus.words() || !(value < modulus))
    {
        throw invalid_argument("Montgomery base must be reduced to the modulus width");
    }
    // Đưa x sang dạng xR mod m.
    return multiply(value, r_squared);
}

BigUInt Montgomery::decode(const BigUInt &value)
{
    if (value.words() != modulus.words() || !(value < modulus))
    {
        throw invalid_argument("Montgomery value must be reduced to the modulus width");
    }
    // Đưa số từ dạng Montgomery về giá trị ban đầu.
    return multiply(value, normal_one);
}

BigUInt Montgomery::power(const BigUInt &encoded_base, const BigUInt &exponent)
{
    if (encoded_base.words() != modulus.words() || !(encoded_base < modulus))
    {
        throw invalid_argument("Montgomery base must be reduced to the modulus width");
    }
    BigUInt result = encoded_one;
    // Duyệt số mũ từ bit cao xuống thấp: bình phương rồi nhân nếu bit bằng 1.
    for (size_t i = exponent.bit_length(); i > 0; i--)
    {
        result = multiply(result, result);
        if (exponent.bit(i - 1))
        {
            result = multiply(result, encoded_base);
        }
    }
    return result;
}

const BigUInt &Montgomery::one() const
{
    return encoded_one;
}
