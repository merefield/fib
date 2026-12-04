# fib

`fib` is a small Go command-line utility that prints the first *N* terms of the Fibonacci or Lucas sequence. It streams the output and uses arbitrary-precision integers, so large terms don't overflow and the full sequence doesn't need to be held in memory.

## Build

You'll need **Go 1.27.4 or later**. From the project directory, run:

```sh
go build -o fib .
```

If Go reports an error obtaining VCS status, build without version-control metadata: `go build -buildvcs=false -o fib .`

## Usage

```text
fib [-l|--lucas] [--newline|--comma] <count>
```

`<count>` is the number of terms to print, not the index of the last term. It must be a non-negative integer. By default, the utility prints one line of space-separated numbers. A count of `0` prints only a newline in any format.

### Fibonacci (default)

Starts with `0, 1`. Each subsequent term is the sum of the previous two.

```console
$ ./fib 10
0 1 1 2 3 5 8 13 21 34
```

### Lucas

Starts with `2, 1` and follows the same addition rule. Use either `-l` or `--lucas` before the count.

```console
$ ./fib --lucas 10
2 1 3 4 7 11 18 29 47 76
```

### Output separators

Use `--newline` for one number per line or `--comma` for a comma-separated line. Put the option before the count. Either option can be combined with Lucas mode, but they cannot be used together.

```console
$ ./fib --newline 5
0
1
1
2
3
$ ./fib --lucas --comma 5
2,1,3,4,7
```

For a long sequence, redirect the output to a file:

```sh
./fib 1000 > fibonacci.txt
```

## Tests

```sh
go test ./...
```