#include "dh.h"

#include <stdexcept>
#include <vector>
using namespace std;

BigUInt random_bits(prng_ctx *rng, size_t words, size_t bits)
{
    BigUInt value(words);
    size_t used = (bits + 31) / 32;
    for (size_t i = 0; i < used; i++)
    {
        value.digits[i] = prng_next_u32(rng);
    }
    // Bỏ các bit thừa nếu số bit cần lấy không chia hết cho 32.
    if (bits % 32 != 0)
    {
        uint32_t mask = (uint32_t(1) << (bits % 32)) - 1;
        value.digits[used - 1] &= mask;
    }
    return value;
}

namespace
{

    BigUInt add_mod(const BigUInt &x, const BigUInt &y, const BigUInt &mod)
    {
        // x và y đã nhỏ hơn mod. Cách này tránh tràn khi tính x + y.
        BigUInt gap = mod - y;
        if (x < gap)
        {
            return x + y;
        }
        return x - gap;
    }

    BigUInt reduce(const BigUInt &x, const BigUInt &mod)
    {
        if (x.words() == mod.words() && x < mod)
        {
            return x;
        }
        BigUInt rem(mod.words());
        const BigUInt one(mod.words(), 1);
        // Đọc thêm từng bit của x và cập nhật phần dư.
        for (size_t i = x.bit_length(); i > 0; i--)
        {
            rem = add_mod(rem, rem, mod);
            if (x.bit(i - 1))
            {
                rem = add_mod(rem, one, mod);
            }
        }
        return rem;
    }

    BigUInt multiply_mod(const BigUInt &x, const BigUInt &y, const BigUInt &mod)
    {
        BigUInt result(mod.words());
        for (size_t i = y.bit_length(); i > 0; i--)
        {
            result = add_mod(result, result, mod);
            if (y.bit(i - 1))
            {
                result = add_mod(result, x, mod);
            }
        }
        return result;
    }

    BigUInt random_below(prng_ctx *rng, const BigUInt &limit)
    {
        const BigUInt one(limit.words(), 1);
        BigUInt largest = limit - one;
        size_t bits = largest.bit_length();
        while (true)
        {
            BigUInt value = random_bits(rng, limit.words(), bits);
            if (value < limit)
            {
                return value;
            }
            // Nếu vượt cận thì lấy lại, không dùng phép chia dư vì có thể lệch phân bố.
        }
    }

    vector<uint32_t> build_small_primes()
    {
        const unsigned limit = 10000;
        vector<bool> composite(limit, false);
        vector<uint32_t> primes;

        // Sàng các số nguyên tố lẻ nhỏ để lọc nhanh ứng viên.
        for (unsigned i = 3; i < limit; i += 2)
        {
            if (composite[i])
            {
                continue;
            }
            primes.push_back(i);
            for (unsigned j = i * i; j < limit; j += 2 * i)
            {
                composite[j] = true;
            }
        }
        return primes;
    }

    // Kiểm tra Miller-Rabin cho số lẻ n > 3.
    // Trả về true nghĩa là có khả năng nguyên tố, không phải chứng minh chắc chắn.
    bool probable_prime(prng_ctx *rng, const BigUInt &n)
    {
        const BigUInt one(n.words(), 1);
        const BigUInt two(n.words(), 2);
        BigUInt n_minus_one = n - one;
        BigUInt base_count = n_minus_one - two;
        BigUInt d = n_minus_one;
        unsigned s = 0;
        // Tách n - 1 thành 2^s * d, trong đó d là số lẻ.
        while (!d.bit(0))
        {
            d.shift_right();
            ++s;
        }

        Montgomery mont(n);
        BigUInt minus_one = mont.encode(n_minus_one);
        const unsigned rounds = 40;
        for (unsigned round = 0; round < rounds; round++)
        {
            // Chọn a trong đoạn [2, n - 2], rồi tính a^d mod n.
            BigUInt a = two + random_below(rng, base_count);
            BigUInt encoded_a = mont.encode(a);
            BigUInt x = mont.power(encoded_a, d);
            if (x == mont.one() || x == minus_one)
            {
                continue;
            }
            for (unsigned r = 1; r < s; r++)
            {
                x = mont.power(x, two);
                if (x == minus_one || x == mont.one())
                {
                    break;
                }
            }
            if (!(x == minus_one))
            {
                return false;
            }
        }
        return true;
    }

}

BigUInt modular_exponentiation(const BigUInt &base, const BigUInt &exponent,
                               const BigUInt &modulus)
{
    const BigUInt zero(modulus.words());
    const BigUInt one(modulus.words(), 1);
    if (modulus == zero)
    {
        throw invalid_argument("modulus cannot be zero");
    }
    if (modulus == one)
    {
        return zero;
    }
    BigUInt reduced_base = reduce(base, modulus);

    if (modulus.bit(0))
    {
        Montgomery mont(modulus);
        BigUInt encoded_base = mont.encode(reduced_base);
        BigUInt result = mont.power(encoded_base, exponent);
        return mont.decode(result);
    }

    // Nếu mô-đun chẵn thì dùng cách nhân bằng cộng và nhân đôi.
    BigUInt result = one;
    for (size_t i = exponent.bit_length(); i > 0; i--)
    {
        result = multiply_mod(result, result, modulus);
        if (exponent.bit(i - 1))
        {
            result = multiply_mod(result, reduced_base, modulus);
        }
    }
    return result;
}

BigUInt generate_safe_prime(prng_ctx *rng, size_t bits)
{
    if (bits < min_prime_bits || bits > max_prime_bits)
    {
        throw invalid_argument("prime size must be between 512 and 4096 bits");
    }
    size_t words = (bits - 1) / 32 + 1;
    const BigUInt one(words, 1);
    // Chỉ tạo danh sách một lần, các lần sau dùng lại.
    static const vector<uint32_t> primes = build_small_primes();
    while (true)
    {
        // q có bits - 1 bit và là số lẻ, khi đó p = 2q + 1 có đủ bits bit.
        BigUInt q = random_bits(rng, words, bits - 1);
        q.set_bit(bits - 2);
        q.set_bit(0);

        bool has_small_factor = false;
        for (size_t i = 0; i < primes.size(); i++)
        {
            uint32_t divisor = primes[i];
            uint32_t rem = q.remainder(divisor);
            // Từ phần dư của q, kiểm tra được cả q lẫn 2q + 1.
            if (rem == 0 || (2 * rem + 1) % divisor == 0)
            {
                has_small_factor = true;
                break;
            }
        }
        if (has_small_factor)
        {
            continue;
        }

        BigUInt p = q + q + one;
        if (probable_prime(rng, q) && probable_prime(rng, p))
        {
            return p;
        }
    }
}

BigUInt generate_private_key(prng_ctx *rng, const BigUInt &p)
{
    const BigUInt two(p.words(), 2);
    const BigUInt three(p.words(), 3);
    if (!(three < p))
    {
        throw invalid_argument("private key interval is empty");
    }
    // Lấy số trong [0, p - 4] rồi cộng 2 để được [2, p - 2].
    BigUInt value = random_below(rng, p - three);
    return value + two;
}

BigUInt find_generator(const BigUInt &p)
{
    const BigUInt one(p.words(), 1);
    const BigUInt two(p.words(), 2);
    if (!(BigUInt(p.words(), 3) < p))
    {
        throw invalid_argument("safe prime must be greater than 3");
    }
    BigUInt q = p - one;
    q.shift_right();
    Montgomery mont(p);
    for (BigUInt g = two; g < p; g = g + one)
    {
        // Với p = 2q + 1, chỉ cần loại các phần tử có bậc 1, 2 hoặc q.
        BigUInt encoded_g = mont.encode(g);
        BigUInt g_squared = mont.power(encoded_g, two);
        BigUInt g_to_q = mont.power(encoded_g, q);
        if (!(g_squared == mont.one()) && !(g_to_q == mont.one()))
        {
            return g;
        }
    }
    throw invalid_argument("no generator found for the supplied modulus");
}
