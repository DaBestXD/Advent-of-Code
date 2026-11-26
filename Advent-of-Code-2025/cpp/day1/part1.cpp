#include <charconv>
#include <cstdint>
#include <cstdlib>
#include <fstream>
#include <ios>
#include <print>
#include <string>

// This is something
auto main() -> int {
    auto stream =
        std::ifstream{"./Advent-of-Code-2025/puzzle_inputs/2025_day1_input.txt",
                      std::ios_base::in};
    if (!stream) {
        std::print("Unable to open file");
    }
    std::string line;
    int64_t pos = 50;
    uint64_t count = 0;
    while (getline(stream, line)) {
        auto view = std::string_view{line};
        int64_t num;
        std::from_chars(view.data() + 1, view.data() + view.size(), num);
        pos += view.data()[0] == 'L' ? -num : num;
        pos = ((pos %= 100) < 0) ? pos + 100 : pos;
        if (pos == 0) {
            count++;
        }
    }
    std::print("Count: {}", count);
    return 0;
}
