# Go-Reloaded

A small text-processing tool: it reads a text file, applies the transformations written inside the text as markers, and writes the result to another file. Go, standard library only.

This was the 01Coding go-reloaded project.

![Terminal demo: read the sample, run Go-Reloaded, and inspect the output](docs/demo.gif)

This 36-second demo shows the sample input, the command, and the resulting file. [Watch the MP4](docs/demo.mp4).

## What it does

It reads `input.txt`, looks for markers such as `(hex)`, `(up)` or `(low, 2)`, applies each one to the word or words before it, fixes punctuation, quotes and the articles `a`/`an`, and writes the result to `output.txt`.

## Run it

```bash
go run . sample.txt output.txt
```

Exactly two arguments are required: the input file and the output file. Anything else prints a usage line and stops.

## Example

Input (`sample.txt` in the repo):

```
Simply add 42 (hex) and 10 (bin) to the text .
i have a apple and an hour to spare
hello world (up) and THIS IS (low, 2) text
she said ' hello there ' and left
wait , what ! really ?
```

Output:

```
Simply add 66 and 2 to the text. i have an apple and an hour to spare hello WORLD and this is text she said 'hello there' and left wait, what! really?
```

## The transformations

| Marker | Effect |
| :--- | :--- |
| `(hex)` | Converts the previous word from hexadecimal to decimal: `42 (hex)` becomes `66` |
| `(bin)` | Converts the previous word from binary to decimal: `10 (bin)` becomes `2` |
| `(up)` | Upper-cases the previous word |
| `(low)` | Lower-cases the previous word |
| `(cap)` | Capitalises the previous word: first letter upper, rest lower |
| `(up, N)` | Upper-cases the previous `N` words |
| `(low, N)` | Lower-cases the previous `N` words |
| `(cap, N)` | Capitalises the previous `N` words |
| punctuation | `:` `;` `.` `,` `!` `?` are attached to the word before them, with no space: `wait , what !` becomes `wait, what!` |
| quotes | `'` is attached to the word it belongs to: `' hello there '` becomes `'hello there'` |
| articles | `a` becomes `an` before a vowel and `an` becomes `a` before a consonant, keeping the original capitalisation. `h` counts as a vowel, so `an hour` stays as it is |

A count larger than the number of words available is clamped to the words that exist. A marker with a missing or non-numeric count is left in the text unchanged.

## How it works

`main.go` reads the input file, calls `processText`, and writes the result. `processText` in `functions.go` splits the text into words with `strings.Fields` and then runs four stages over the word slice:

1. `applyModifiers` walks the words once. Words that are not markers are appended to the result; a marker rewrites the last word already in the result (or the last `N` words for the counted forms), which is why the markers always act backwards on the text before them.
2. `formatPunctuation` moves punctuation onto the preceding word, splitting a word that has punctuation inside it.
3. `formatQuotes` pairs `'` markers with the words between them so quotes sit tight against the text.
4. `fixArticles` looks at the word after `a`/`an` and picks the correct article.

The words are then joined with single spaces. Everything is a slice of strings and a linear pass per stage; there are no regular expressions and no third-party packages.

## Project structure

```text
go-reloaded/
├── main.go       # argument handling, file read, processText, file write
├── functions.go  # the four transformation stages and the hex/bin helpers
├── sample.txt    # example input used in the README
├── go.mod
└── README.md
```

## Notes and limits

- The output is one line. Input line breaks are not preserved, because the text is split into words and joined with single spaces.
- There are no automated tests in this repository. The transformations above were checked by running the sample; `processText` is a pure function and is the obvious place to start if tests are added.
- An invalid hexadecimal or binary value prints `Invalid hexadecimal : ...` (or binary) to stdout and leaves the word as it was, so the diagnostic ends up in the terminal rather than in the output file.
- Argument and file errors print a message and return; the process still exits with status 0.
