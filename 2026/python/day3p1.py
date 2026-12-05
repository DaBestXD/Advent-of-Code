from pathlib import Path


REAL = Path("./puzzle_inputs/day3.txt").open().readlines()

# 142 x 142 square
S1 = [
    "#.###",
    ".##.#",
    "##.##",
    ".#.#.",
    ".##.#",
]


def main() -> None:
    count = 0
    grid = REAL
    for y, row in enumerate(grid):
        for x_, x in enumerate(row.strip("\n")):
            # top left corner is at column[x_]
            if x != "#":
                continue
            top_right_pos = x_ + 1
            while top_right_pos < len(row):
                # top right corner here
                if (
                    row[top_right_pos] == "#"
                    and (bot_left := top_right_pos - x_ + y) < len(grid)
                    and grid[bot_left][x_] == "#"
                    and grid[bot_left][top_right_pos] == "#"
                ):
                    count += 1
                top_right_pos += 1
    print(count)
    # 331


if __name__ == "__main__":
    main()
