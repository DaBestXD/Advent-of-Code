from pathlib import Path

REAL = Path("./puzzle_inputs/day1.txt")
SAMPLE = "57 57 55 57 76 78 57 45 43 78 43 76 43 78 57 45 57 76 43 43 76"


def main() -> None:
    nums: dict[int, int] = {}

    for i in REAL.open().readlines():
        n = int(i.rstrip("\n"))
        if nums.get(n) is None:
            nums[n] = 0
        else:
            nums[n] += 1
    ans = 1
    for i in sorted(nums.items(), key=lambda count: count[1], reverse=True)[:3]:
        ans *= i[0]
    print(ans)


# Find 3 most common IDs then multiply

if __name__ == "__main__":
    main()
