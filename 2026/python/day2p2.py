from pathlib import Path

REAL = Path("../puzzle_inputs/day2.txt").read_text().rstrip()

S1 = "vrvbvg"
S2 = "groovyyoyo"
S3 = "roygbvroygbvroygbv"
S4 = "rybryb"

MAPPING: dict[str, int] = {
    "r": 0,
    "o": 1,
    "y": 2,
    "g": 3,
    "b": 4,
    "v": 5,
}
# sort all r's to the front
# then sort all  v's to the front
# continue in descending order until o


# vrvbvg
# -> rvvvbg
def main() -> None:
    instruction_dict: dict[str, int] = {}
    sum = 0
    for let in REAL:
        if instruction_dict.get(let) is None:
            instruction_dict[let] = 0
        else:
            instruction_dict[let] += 1
    TRACK = set("rvbgyo")
    # no non zero values in counts for instructions
    # assume step of 5 for each instruction
    for instruction in TRACK:
        count = instruction_dict.get(instruction)
        if count is None:
            continue
        else:
            sum += (count * 6) + 5
    diff = TRACK ^ set(instruction_dict.keys())
    if len(diff) > 1:
        sum -= len(diff)
    print(f"Sum: {sum}")


if __name__ == "__main__":
    main()
