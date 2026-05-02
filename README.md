# lem-in

`lem-in` is a Go implementation of the Tomorrow School / 01 Edu ant farm project.

The program reads an ant colony from a file, validates the input, finds efficient non-conflicting paths from `##start` to `##end`, then prints the original colony followed by the ants' movements turn by turn.

## Objectives

The goal is to move all ants from the start room to the end room in the fewest practical number of turns.

At the beginning, every ant is in the room marked by `##start`. The program must move them through tunnels until every ant reaches the room marked by `##end`.

The solution must respect these rules:

- each room can contain only one ant at a time, except `##start` and `##end`
- each tunnel can be used only once per turn
- each ant can move only once per turn
- every movement must go through an existing tunnel
- only moved ants are printed
- invalid input must not crash the program

## Allowed Packages

Only standard Go packages are used.

The project has no third-party dependencies.

## Input Format

The program receives one file path as an argument:

```bash
go run . <file>
```

The input file must contain:

```text
number_of_ants
rooms
links
```

### Ants

The first valid line must be a positive integer:

```text
4
```

### Rooms

A room is defined as:

```text
name coord_x coord_y
```

Example:

```text
room1 2 5
start 0 3
42 8 9
```

Room rules:

- a room name must not start with `L`
- a room name must not start with `#`
- a room name must not contain spaces
- room coordinates must be integers
- room names must be unique
- room coordinates must be unique

The start and end rooms are marked with commands:

```text
##start
start 0 3
##end
end 10 3
```

### Links

A link joins two existing rooms:

```text
room1-room2
```

Example:

```text
start-A
A-B
B-end
```

Link rules:

- a link connects exactly two rooms
- both rooms must already exist
- a room cannot link to itself
- duplicate links are invalid

### Comments and Commands

Single `#` comments are ignored:

```text
# this is a comment
```

The accepted commands are:

```text
##start
##end
```

Any invalid data returns:

```text
ERROR: invalid data format
```

## Output Format

On success, the program prints:

1. the validated input content
2. an empty line
3. the ants' movements, one turn per line

A movement has this format:

```text
Lx-y
```

Where:

- `x` is the ant number
- `y` is the destination room name

Several ants can move in the same turn:

```text
L1-A L2-B L3-C
```

## Example

Input file:

```text
4
##start
0 0 3
2 2 5
3 4 0
##end
1 8 3
0-2
2-3
3-1
```

Run:

```bash
go run . testdata/example00.txt
```

Output:

```text
4
##start
0 0 3
2 2 5
3 4 0
##end
1 8 3
0-2
2-3
3-1

L1-2
L1-3 L2-2
L1-1 L2-3 L3-2
L2-1 L3-3 L4-2
L3-1 L4-3
L4-1
```

## More Usage Examples

Run with a file inside `testdata`:

```bash
go run . testdata/example01.txt
```

Run with only the example filename:

```bash
go run . example01.txt
```

Invalid input:

```bash
go run . testdata/badexample00.txt
```

Output:

```text
ERROR: invalid data format
```

## Project Structure

```text
.
|-- main.go
|-- go.mod
|-- funcs
|   |-- types.go
|   |-- parser.go
|   |-- paths.go
|   |-- moves.go
|   |-- printer.go
|   `-- funcs_test.go
`-- testdata
    |-- example00.txt
    |-- example01.txt
    |-- example02.txt
    |-- example03.txt
    |-- example04.txt
    |-- example05.txt
    |-- example06.txt
    |-- example07.txt
    |-- badexample00.txt
    `-- badexample01.txt
```

## Implementation Overview

The program is split into small packages under `funcs`:

- `parser.go` reads and validates the ant farm
- `paths.go` finds compatible paths from start to end
- `moves.go` assigns ants to paths and builds turn-by-turn movements
- `printer.go` prints the original farm and generated moves
- `types.go` defines the graph structures

The entry point in `main.go` only handles CLI arguments and error output.

## Testing

Run all tests:

```bash
go test ./...
```

The tests cover:

- valid input parsing
- invalid input parsing
- unknown command rejection
- path discovery
- movement generation
- audit example turn limits
- bad example error handling
- room occupancy and tunnel usage rules
- confirmation that all ants end in `##end`

## Error Handling

For invalid input, missing files, missing start or end rooms, invalid ant count, duplicate rooms, duplicate coordinates, invalid links, self-links, or impossible colonies, the program prints:

```text
ERROR: invalid data format
```

## Bonus

This repository does not include an ant farm visualizer.

## Authors

- Asylbek Abdibay
- Kairzhan Orynbek
