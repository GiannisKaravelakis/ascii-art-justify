# ASCII Art Justify

A Go program that generates ASCII art from text with various alignment options including justification.

## Features

- Convert text to ASCII art using different fonts (standard, shadow, thinkertoy)
- Support for multiple alignments: left, right, center, justify
- Output to terminal or file
- Handles multi-line input with proper justification

## Installation

1. Clone the repository:
   ```bash
   git clone https://platform.zone01.gr/git/gkaravel/ascii-art-justify
   cd ascii-art-justify
   ```

2. Ensure you have Go installed (version 1.16 or later).

3. Build the program:
   ```bash
   go build ./cmd
   ```

## Usage

```bash
go run ./cmd [OPTIONS] [STRING] [BANNER]

# Or after building:
./main [OPTIONS] [STRING] [BANNER]
```

### Options

- `--align=<alignment>` or `-align=<alignment>`: Set text alignment
  - `left`: Left-align the text (default)
  - `right`: Right-align the text
  - `center`: Center-align the text
  - `justify`: Justify the text to fill the terminal width
- `--output=<filename>` or `-output=<filename>`: Write output to a file instead of stdout

### Arguments

- `STRING`: The text to convert to ASCII art (required)
- `BANNER`: The font to use (optional, default: standard)
  - `standard`
  - `shadow`
  - `thinkertoy`

### Examples

1. Basic usage with default settings:
   ```bash
   go run ./cmd "Hello World"
   ```

2. Center-align text:
   ```bash
   go run ./cmd --align=center "Hello World"
   ```

3. Justify text:
   ```bash
   go run ./cmd --align=justify "This is a long sentence that will be justified to fill the terminal width."
   ```

4. Use shadow font and save to file:
   ```bash
   go run ./cmd --output=output.txt "Hello" shadow
   ```

5. Right-align with thinkertoy font:
   ```bash
   go run ./cmd --align=right "Hello" thinkertoy
   ```

## Requirements

- Go 1.16 or later
- Terminal that supports ioctl for width detection (fallback to 120 characters)

## Project Structure

```
ascii-art-justify/
├── cmd/
│   └── main.go          # Main application entry point
├── internal/
│   ├── dictionary.go    # ASCII art font loading
│   ├── fileio.go        # File I/O utilities
│   ├── terminalWidth.go # Terminal width detection
│   └── transform.go     # Text transformation and alignment logic
├── data/
│   ├── standard.txt     # Standard ASCII font
│   ├── shadow.txt       # Shadow font
│   └── thinkertoy.txt   # Thinkertoy font
└── README.md            # This file
```

## Testing

Run the tests:
```bash
go test ./...
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Run tests
6. Submit a pull request

## License
- Licensed under the MIT License. See the [`LICENSE`](LICENSE) file for details.