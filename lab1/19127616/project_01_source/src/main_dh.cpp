#include "dh.h"

#include <chrono>
#include <iostream>
#include <stdexcept>
#include <string>
using namespace std;

int main(int argc, char **argv)
{
    try
    {
        size_t bits = min_prime_bits;
        if (argc > 2)
        {
            throw invalid_argument("too many arguments");
        }

        // Không truyền tham số thì dùng 512 bit.
        if (argc == 2)
        {
            string input = argv[1];
            if (input.empty())
            {
                throw invalid_argument("bits must be an integer from 512 to 4096");
            }
            for (size_t i = 0; i < input.size(); i++)
            {
                if (input[i] < '0' || input[i] > '9')
                {
                    throw invalid_argument("bits must be an integer from 512 to 4096");
                }
            }
            unsigned long input_bits = stoul(input);
            if (input_bits < min_prime_bits || input_bits > max_prime_bits)
            {
                throw invalid_argument("bits must be an integer from 512 to 4096");
            }
            bits = static_cast<size_t>(input_bits);
        }

        // Lấy seed từ hệ điều hành để mỗi lần chạy có dãy ngẫu nhiên mới.
        uint8_t seed[32];
        randombytes(seed, sizeof(seed));
        prng_ctx rng;
        prng_seed(&rng, seed, sizeof(seed));

        // 1. Sinh p và tìm phần tử sinh g.
        chrono::steady_clock::time_point start = chrono::steady_clock::now();
        cout << "Generating a " << bits << "-bit safe prime..." << endl;
        BigUInt p = generate_safe_prime(&rng, bits);
        chrono::steady_clock::time_point finish = chrono::steady_clock::now();
        BigUInt g = find_generator(p);

        // 2. Alice giữ khóa a, Bob giữ khóa b.
        BigUInt a = generate_private_key(&rng, p);
        BigUInt b = generate_private_key(&rng, p);

        // 3. Tính hai giá trị công khai A và B để trao đổi.
        BigUInt A = modular_exponentiation(g, a, p);
        BigUInt B = modular_exponentiation(g, b, p);

        // 4. Mỗi bên dùng giá trị công khai của bên kia để tính bí mật chung.
        BigUInt alice_secret = modular_exponentiation(B, a, p);
        BigUInt bob_secret = modular_exponentiation(A, b, p);
        bool same_secret = (alice_secret == bob_secret);

        cout << "p = " << p << '\n';
        cout << "g = " << g << '\n';
        cout << "A = " << A << '\n';
        cout << "B = " << B << '\n';
        cout << "Alice shared secret = " << alice_secret << '\n';
        cout << "Bob shared secret   = " << bob_secret << '\n';
        cout << "Shared secrets match: " << (same_secret ? "yes" : "no") << '\n';

        double seconds = chrono::duration<double>(finish - start).count();
        cout << "Safe prime generation: " << seconds << " s\n";
        return same_secret ? 0 : 1;
    }
    catch (const exception &error)
    {
        cerr << "Error: " << error.what() << "\nUsage: dh [bits]\n";
        return 2;
    }
}
