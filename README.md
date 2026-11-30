# GoPlaybook

Nine standalone Go exercises for practicing basic syntax, the standard library, and goroutines. Each file is its own command-line program.

## Run the exercises

Install [Go](https://go.dev/dl/). The smoke tests run on Go 1.27.4. From the project directory, run one file at a time with `go run <filename.go>`. All examples use the standard library.

| Exercise | Command | What to try |
| --- | --- | --- |
| Hello World | `go run hello_world.go` | Prints `Hello, world!`. |
| Variables and printing | `go run basics_demo.go` | Prints a greeting and the values `1 2`. |
| Float truncation | `go run float_to_int_truncate.go` | Enter `-3.9` to get `-3`. Invalid and out-of-range input reports an error. |
| Sorted integers | `go run interactive_sorted_integers.go` | Enter `3`, `-2`, and `3` to get `[-2 3 3]`. Enter `X` or end input to quit. |
| JSON | `go run json_marshal_demo.go` | Encodes a map with `name` and `addr` fields. |
| Read names from a file | `go run read_names_from_file.go` | Enter `name.txt` to print four sample names. Each input line needs two whitespace-separated names. Lines with other counts are skipped. |
| String pattern | `go run string_pattern_checker.go` | Enter `I am in` to match. The check is case-insensitive and ignores surrounding whitespace. |
| Word count | `go run word_frequency_analyzer.go -s 'Go, go!'` | Prints `map[go:2]`. Pass `-ss text.txt` to use the sample text file. |
| Goroutines | `go run goroutine_basics.go` | Runs three tasks sequentially and then concurrently. A `WaitGroup` waits for all three concurrent tasks to finish before reporting the elapsed time. |

The word counter treats spaces, tabs, and line breaks as separators. It ignores case and strips punctuation from the start and end of each word. Supply one option, `-s` for text or `-ss` for a file.

## Verification

[GitHub Actions](https://github.com/samrudhi-builds/GoPlaybook/actions) smoke-tests all nine exercises individually. The goroutine check also runs with Go’s race detector.

## License

[MIT](LICENSE.md)
