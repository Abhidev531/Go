# gosort

A Go command-line program for concurrent chunk sorting of integers.

## How to Run

Ensure you have Go installed (version 1.25 or later).

### Mode 1: Random Numbers
Generate and sort N random integers (N >= 10).

```bash
go run . -r N
```

Example:
```bash
go run . -r 20
```

### Mode 2: Input File
Read integers from a text file (one integer per line) and sort them.

The file must contain at least 10 valid integers.

```bash
go run . -i input.txt
```

Example:
Create `input.txt` with:
```
10
5
20
...
```

Then run:
```bash
go run . -i input.txt
```

### Mode 3: Directory Mode
Process all `.txt` files in a directory, sort each file's integers concurrently, and output sorted files to a new directory.

The new directory will be named `incoming_sorted_<firstname>_<surname>_<studentID>`.

Each input file must contain at least 10 valid integers.

```bash
go run . -d incoming
```

## Design Decisions

- Random numbers are generated in the range [0, 1000000).
- Chunking uses ceil(sqrt(n)) chunks, minimum 4.
- Chunks are sorted concurrently using goroutines and sync.WaitGroup.
- Merging uses a min-heap to efficiently merge sorted chunks.
- Error handling includes validation for arguments, file existence, and minimum number of integers.