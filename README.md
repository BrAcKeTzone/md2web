# md2web

A lightweight, offline Markdown-to-HTML command-line converter written in Go.

`md2web` converts Markdown files into standalone HTML documents that can be opened in any modern web browser. It embeds the required HTML, CSS, and JavaScript, so the generated files work offline without external dependencies.

## Features

- Convert Markdown files into standalone HTML documents.
- Automatically generate the output filename.
- Support `.md` and `.markdown` extensions.
- Syntax highlighting using Chroma.
- Embedded HTML, CSS, and JavaScript.
- Light and dark themes.
- Copy-to-clipboard buttons for code blocks.
- Optional text protection using the `-u` flag.
- No external CDN or remote dependencies.
- No separate CSS or JavaScript output files.

## Requirements

- Go 1.24.3 or later.
- Windows, Linux, or macOS.

## Installation

### 1. Clone or download the project

Clone the repository:

```bash
git clone https://github.com/USERNAME/md2web.git
```

Or download and extract the project manually.

> Replace `USERNAME` with your GitHub username or organization.

### 2. Navigate to the project directory

```bash
cd md2web
```

### 3. Download dependencies

```bash
go mod tidy
```

### 4. Build the executable

**Windows (PowerShell):**

```powershell
go build -o md2web.exe .
```

**Linux and macOS:**

```bash
go build -o md2web .
```

The executable will be generated inside the project directory.

## Usage

You can run `md2web` by specifying the Markdown file you want to convert.

### Basic conversion

```bash
md2web notes.md
```

The generated HTML file will automatically use the same filename:

```text
notes.md
notes.html
```

### Convert a file using its path

```bash
md2web ./documents/notes.md
```

Windows PowerShell:

```powershell
.\md2web.exe .\documents\notes.md
```

### Enable text protection

Use the `-u` flag to disable ordinary text selection and copying in the generated HTML document.

```bash
md2web -u notes.md
```

Windows PowerShell:

```powershell
.\md2web.exe -u .\notes.md
```

This option disables:

- Text selection.
- Copying using keyboard shortcuts.
- Cutting text.
- Right-click context menus.
- Text dragging.

**Note:** Text protection is a deterrent, not complete content protection. Users can still retrieve content through browser developer tools, page source, or screenshots.

### Display available options

```bash
md2web -h
```

## Make md2web Available Anywhere

To execute `md2web` from any directory without specifying its full executable path, add its installation directory to your system's `PATH` environment variable.

You can place the executable in a dedicated directory or use the project directory directly.

### Windows

1. Build the executable:

```powershell
go build -o md2web.exe .
```

2. Create a directory for command-line applications:

```powershell
New-Item -ItemType Directory -Force -Path "$HOME\bin"
```

3. Copy the executable:

```powershell
Copy-Item .\md2web.exe "$HOME\bin\md2web.exe"
```

4. Add the directory to your user PATH:

```powershell
$userPath = [Environment]::GetEnvironmentVariable("Path", "User")

if (($userPath -split ";") -notcontains "$HOME\bin") {
    $newPath = if ([string]::IsNullOrWhiteSpace($userPath)) {
        "$HOME\bin"
    } else {
        "$userPath;$HOME\bin"
    }

    [Environment]::SetEnvironmentVariable("Path", $newPath, "User")
}
```

5. Restart PowerShell or open a new terminal.

6. Verify the installation:

```powershell
md2web -h
```

You can now execute the command from any directory:

```powershell
md2web notes.md
md2web -u notes.md
```

### Linux

1. Build the executable:

```bash
go build -o md2web .
```

2. Create a directory for the executable:

```bash
mkdir -p "$HOME/.local/bin"
```

3. Copy the executable:

```bash
cp md2web "$HOME/.local/bin/md2web"
```

4. Make it executable:

```bash
chmod +x "$HOME/.local/bin/md2web"
```

5. Add the directory to your PATH.

For Bash:

```bash
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.bashrc
source ~/.bashrc
```

For Zsh:

```bash
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zshrc
source ~/.zshrc
```

6. Verify the installation:

```bash
md2web -h
```

You can now execute `md2web` from any directory.

### macOS

1. Build the executable:

```bash
go build -o md2web .
```

2. Create a directory for command-line applications:

```bash
mkdir -p "$HOME/.local/bin"
```

3. Copy the executable:

```bash
cp md2web "$HOME/.local/bin/md2web"
```

4. Make it executable:

```bash
chmod +x "$HOME/.local/bin/md2web"
```

5. Add the directory to your PATH.

For the default Zsh shell:

```bash
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zshrc
source ~/.zshrc
```

For Bash:

```bash
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.bashrc
source ~/.bashrc
```

6. Verify the installation:

```bash
md2web -h
```

You can now use `md2web` from any directory.

## Building for Different Platforms

Go supports cross-compilation, allowing you to build executables for different operating systems and processor architectures from a single development machine.

You do not need to install the target operating system to build its executable.

### Supported Build Targets

| Operating System | Architecture          | Output                     |
| ---------------- | --------------------- | -------------------------- |
| Windows          | AMD64 (64-bit)        | `md2web-windows-amd64.exe` |
| Windows          | ARM64                 | `md2web-windows-arm64.exe` |
| Linux            | AMD64 (64-bit)        | `md2web-linux-amd64`       |
| Linux            | ARM64                 | `md2web-linux-arm64`       |
| macOS            | AMD64 (Intel)         | `md2web-darwin-amd64`      |
| macOS            | ARM64 (Apple Silicon) | `md2web-darwin-arm64`      |

### Build for Windows

```bash
GOOS=windows GOARCH=amd64 go build -o md2web-windows-amd64.exe .
```

For Windows ARM64:

```bash
GOOS=windows GOARCH=arm64 go build -o md2web-windows-arm64.exe .
```

### Build for Linux

```bash
GOOS=linux GOARCH=amd64 go build -o md2web-linux-amd64 .
```

For Linux ARM64:

```bash
GOOS=linux GOARCH=arm64 go build -o md2web-linux-arm64 .
```

### Build for macOS

For Intel-based Macs:

```bash
GOOS=darwin GOARCH=amd64 go build -o md2web-darwin-amd64 .
```

For Apple Silicon Macs (M1, M2, M3, M4, and newer):

```bash
GOOS=darwin GOARCH=arm64 go build -o md2web-darwin-arm64 .
```

### Build All Platforms

If you want to generate all supported executables at once, you can run the following commands.

**Linux/macOS (Bash or Zsh):**

```bash
GOOS=windows GOARCH=amd64 go build -o md2web-windows-amd64.exe .
GOOS=windows GOARCH=arm64 go build -o md2web-windows-arm64.exe .

GOOS=linux GOARCH=amd64 go build -o md2web-linux-amd64 .
GOOS=linux GOARCH=arm64 go build -o md2web-linux-arm64 .

GOOS=darwin GOARCH=amd64 go build -o md2web-darwin-amd64 .
GOOS=darwin GOARCH=arm64 go build -o md2web-darwin-arm64 .
```

**Windows PowerShell:**

```powershell
$env:GOOS = "windows"
$env:GOARCH = "amd64"
go build -o md2web-windows-amd64.exe .

$env:GOARCH = "arm64"
go build -o md2web-windows-arm64.exe .

$env:GOOS = "linux"
$env:GOARCH = "amd64"
go build -o md2web-linux-amd64 .

$env:GOARCH = "arm64"
go build -o md2web-linux-arm64 .

$env:GOOS = "darwin"
$env:GOARCH = "amd64"
go build -o md2web-darwin-amd64 .

$env:GOARCH = "arm64"
go build -o md2web-darwin-arm64 .

Remove-Item Env:GOOS
Remove-Item Env:GOARCH
```

The generated executables will be available in your current project directory.

> These commands assume your project does not require platform-specific CGO libraries. If you introduce CGO dependencies later, cross-compilation may require additional toolchains.

## Project Structure

```text
md2web/
├── cmd/
│   └── root.go
├── internal/
│   ├── builder/
│   │   └── page.go
│   ├── converter/
│   │   └── markdown.go
│   └── templates/
│       ├── embed.go
│       ├── layout.html
│       └── style.css
├── examples/
│   └── sample.md
├── go.mod
├── go.sum
├── main.go
└── README.md
```

## Examples

Convert a Markdown file:

```bash
md2web README.md
```

Convert a Markdown file with text protection:

```bash
md2web -u README.md
```

Convert a file inside another directory:

```bash
md2web ./examples/sample.md
```

## Offline Support

The generated HTML document contains its required styling and scripts.

This means:

- No internet connection is required to view the generated HTML.
- No external CDN is required.
- No additional CSS or JavaScript files are needed.
- The output can be shared and opened on another computer.

## License

Specify your preferred license here, such as MIT, Apache-2.0, or GPL-3.0.
