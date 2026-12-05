from pathlib import Path

REAL = Path("./puzzle_inputs/day2.txt").read_text().rstrip()

S1 = "roygbv"
S2 = "vbgyor"
S3 = "vvvvvv"
S4 = "obbvb"

MAPPING: dict[str, int] = {
    "r": 0,
    "o": 1,
    "y": 2,
    "g": 3,
    "b": 4,
    "v": 5,
}
# NOTE: print debug only not needed for solution
REV_MAPPING: dict[int, str] = {
    0: "r",
    1: "o",
    2: "y",
    3: "g",
    4: "b",
    5: "v",
}
# if pos == instruction += 6
# ex: pos(a) -> int(a) += 6
# pos < instruction
# ex: pos(r) -> int(o)
# instruction - pos
# r -> v (dis 5)
# o -> y (dis 1)
# o -> v (dis 4)
# pos > instruction(shit breaks)
# if pos == 'v' += (instruction + 1)
# elif (6 - pos) + (instruction + 1)
# b -> instruction(o) = dis(3)
# (6 - 4) = 2 -> 2 + instruction(o)[1] = 3
# g -> instruction(r) = dis(3)
# (6 - 3) = 3 -> 3 + instruction(o)[0] = 3
# b[4] -> instruction(g[3]) = dis(5)
# (6 - 4) = 2 -> 2 + 3 = dis(5)
# v[5] -> b[4] dis = 5
# 6 - 5 = 1 + 4


def main() -> None:
    # pos 0-5
    pos, sum = 0, 0
    for instruction in REAL:
        if pos == MAPPING[instruction]:
            dis = 6
        elif pos < MAPPING[instruction]:
            dis = MAPPING[instruction] - pos
        else:
            dis = (6 - pos) + (MAPPING[instruction] + (1 if instruction == "v" else 0))
        sum += dis
        pos += dis
        pos %= 6
        # print(f"Dis: {dis}, Pos: {pos}, Ins: {instruction}")
    print(f"Sum: {sum}")


def adin_solution() -> None:
    pos, sum = 0, 0
    for instruction in REAL:
        num_int = MAPPING[instruction]
        distance = 0
        if num_int == pos:
            sum += 6
            continue
        while pos != num_int:
            pos = (pos + 1) % 6
            distance += 1
        sum += distance
    print(sum)


if __name__ == "__main__":
    adin_solution()
