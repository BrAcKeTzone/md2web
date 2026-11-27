# Welcome to md2web

**md2web** is a command-line application written in **Go** that converts Markdown documents into standalone HTML files.

This document is designed to test different Markdown elements, formatting rules, syntax highlighting, mathematical expressions, and other features that may appear in real-world Markdown documents.

---

# 1. Basic Markdown Formatting

## 1.1 Headings

# Heading Level 1

## Heading Level 2

### Heading Level 3

#### Heading Level 4

##### Heading Level 5

###### Heading Level 6

## 1.2 Text Formatting

This is **bold text**.

This is _italic text_.

This is _**bold and italic text**_.

This is ~~strikethrough text~~.

This is `inline code`.

This is <u>underlined text using HTML</u>.

This is a normal paragraph with **bold**, _italic_, ~~strikethrough~~, and `inline code` combined.

## 1.3 Paragraphs and Line Breaks

This is the first paragraph.

This is the second paragraph. Markdown separates paragraphs using blank lines.

This sentence ends with two spaces followed by a line break.  
This sentence should appear on the next line.

This is another paragraph containing a  
manual line break.

## 1.4 Horizontal Rules

Here is the first section.

---

Here is the second section.

---

Here is the third section.

---

# 2. Lists

## 2.1 Unordered Lists

- Apple
- Banana
- Orange
- Mango

Alternative unordered list markers:

- First item
- Second item
- Third item

* First item
* Second item
* Third item

## 2.2 Ordered Lists

1. Install Go.
2. Download the md2web source code.
3. Build the application.
4. Execute the application.
5. Open the generated HTML file.

## 2.3 Nested Unordered Lists

- Programming Languages
  - Go
  - Python
  - JavaScript
  - C++
- Web Technologies
  - HTML
  - CSS
  - React
- Databases
  - MySQL
  - PostgreSQL
  - SQLite

## 2.4 Nested Ordered Lists

1. Development
   1. Create the project.
   2. Write the source code.
   3. Test the application.
2. Deployment
   1. Build the executable.
   2. Distribute the application.

## 2.5 Mixed Nested Lists

1. Frontend Development
   - HTML
   - CSS
   - JavaScript
2. Backend Development
   - Go
   - Node.js
   - Python
3. Database Management
   - MySQL
   - PostgreSQL

## 2.6 Task Lists (GFM)

- [x] Create the Go project.
- [x] Implement Markdown conversion.
- [x] Generate standalone HTML.
- [ ] Add mathematical expression support.
- [ ] Test different Markdown documents.
- [ ] Improve error handling.

# 3. Links and References

## 3.1 Inline Links

Visit the [Go website](https://go.dev/).

Visit the [GitHub website](https://github.com/).

## 3.2 Links with Titles

[Go Documentation](https://go.dev/doc/ "Official Go documentation")

## 3.3 Automatic Links

https://go.dev/

https://github.com/

## 3.4 Email Links

Contact: <example@example.com>

## 3.5 Reference-Style Links

This is a [reference-style link][go-docs].

This is another [reference link][github].

[go-docs]: https://go.dev/doc/
[github]: https://github.com/

# 4. Blockquotes

## 4.1 Simple Blockquote

> Markdown is a lightweight markup language that allows users to format plain text.

## 4.2 Multiple Paragraphs

> This is the first paragraph inside a blockquote.
>
> This is the second paragraph inside the same blockquote.

## 4.3 Nested Blockquotes

> This is the outer blockquote.
>
> > This is a nested blockquote.
> >
> > > This is another nested level.

## 4.4 Blockquote with Other Elements

> ## Important Information
>
> This blockquote contains **bold text**, _italic text_, and `inline code`.
>
> - First item
> - Second item
>
> ```go
> fmt.Println("Code inside a blockquote")
> ```

# 5. Tables

## 5.1 Basic Table

| Language   | Purpose                 | Type        |
| ---------- | ----------------------- | ----------- |
| Go         | Application development | Compiled    |
| Python     | General programming     | Interpreted |
| JavaScript | Web development         | Interpreted |
| C++        | System programming      | Compiled    |

## 5.2 Table Alignment

| Left Aligned | Center Aligned | Right Aligned |
| :----------- | :------------: | ------------: |
| Left         |     Center     |         Right |
| Go           |     Python     |    JavaScript |
| HTML         |      CSS       |         React |

## 5.3 Table with Formatting

| Feature  | Description            | Status     |
| -------- | ---------------------- | ---------- |
| **Bold** | Important information  | Complete   |
| _Italic_ | Emphasized information | Complete   |
| `Code`   | Inline source code     | Complete   |
| ~~Old~~  | Removed feature        | Deprecated |

## 5.4 Table with Links

| Resource | Link                                                  |
| -------- | ----------------------------------------------------- |
| Go       | [Official Website](https://go.dev/)                   |
| GitHub   | [Official Website](https://github.com/)               |
| Goldmark | [GitHub Repository](https://github.com/yuin/goldmark) |

# 6. Code Blocks and Syntax Highlighting

## 6.1 Plain Text

```
This is a plain text code block.
No programming language is specified.
Special characters: !@#$%^&*()_+-={}[]
```

## 6.2 Go

```go
package main

import (
    "fmt"
    "math"
)

func main() {
    radius := 5.0
    area := math.Pi * radius * radius

    fmt.Printf("Radius: %.2f\n", radius)
    fmt.Printf("Area: %.2f\n", area)
}
```

## 6.3 JavaScript

```javascript
class Calculator {
  constructor(value = 0) {
    this.value = value;
  }

  add(number) {
    this.value += number;
    return this;
  }

  multiply(number) {
    this.value *= number;
    return this;
  }
}

const result = new Calculator(10).add(5).multiply(2);

console.log(result.value);
```

## 6.4 Python

```python
class Student:
    def __init__(self, name, grade):
        self.name = name
        self.grade = grade

    def display(self):
        print(f"Student: {self.name}")
        print(f"Grade: {self.grade}")


student = Student("Alex", 95)
student.display()
```

## 6.5 HTML

```html
<!DOCTYPE html>
<html lang="en">
  <head>
    <meta charset="UTF-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <title>HTML Test</title>
  </head>
  <body>
    <h1>Hello, md2web!</h1>
    <p>This is an HTML example.</p>
  </body>
</html>
```

## 6.6 CSS

```css
:root {
  --primary-color: #2563eb;
  --background-color: #ffffff;
}

body {
  margin: 0;
  padding: 20px;
  font-family: Arial, sans-serif;
  background: var(--background-color);
}

h1 {
  color: var(--primary-color);
}
```

## 6.7 SQL

```sql
CREATE TABLE students (
    id INT PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(150) UNIQUE,
    grade DECIMAL(5, 2)
);

INSERT INTO students (name, email, grade)
VALUES ('Alex', 'alex@example.com', 95.50);

SELECT *
FROM students
WHERE grade >= 90
ORDER BY grade DESC;
```

## 6.8 JSON

```json
{
  "application": "md2web",
  "version": "1.0.0",
  "language": "Go",
  "features": ["Markdown conversion", "Syntax highlighting", "Math rendering"],
  "offline": true
}
```

## 6.9 Bash

```bash
#!/bin/bash

APP="md2web"

echo "Building $APP..."

go build -o md2web .

echo "Build completed!"
```

## 6.10 Diff

```diff
- Old implementation
+ New implementation

- return "Hello"
+ return "Hello, md2web!"
```

# 7. Mathematical Expressions

## 7.1 Inline Mathematics

The famous equation is \(E = mc^2\).

The Pythagorean theorem is \(a^2 + b^2 = c^2\).

The area of a circle is \(A = \pi r^2\).

## 7.2 Basic Arithmetic

\[ 1 + 1 = 2 \]

\[ 100 - 25 = 75 \]

\[ 12 \times 8 = 96 \]

\[ \frac{100}{4} = 25 \]

## 7.3 Fractions

\[ \frac{a+b}{c+d} \]

\[ \frac{1}{2} + \frac{1}{3} = \frac{5}{6} \]

## 7.4 Subscripts and Superscripts

\[ x^2 + y^2 = z^2 \]

\[ H_2O \]

\[ a_n = a_1 + (n-1)d \]

## 7.5 Square Roots

\[ \sqrt{25} = 5 \]

\[ \sqrt{x^2+y^2} \]

\[ \sqrt[3]{27} = 3 \]

## 7.6 Summation

\[ \sum_{i=1}^{n} i = \frac{n(n+1)}{2} \]

## 7.7 Integrals

\[ \int_0^1 x^2 \, dx = \frac{1}{3} \]

## 7.8 Limits

\[ \lim_{x \to 0} \frac{\sin x}{x} = 1 \]

## 7.9 Greek Letters

\[ \alpha + \beta = \gamma \]

\[ \theta = 90^\circ \]

\[ \Delta x = x_2 - x_1 \]

## 7.10 Matrices

\\[ A = \begin{bmatrix} 1 & 2 \\ 3 & 4 \end{bmatrix} \\]

## 7.11 Aligned Equations

\\[ \begin{aligned} x + y &= 10 \\ x - y &= 2 \\ 2x &= 12 \\ x &= 6 \end{aligned} \\]

# 8. Images

## 8.1 External Image

![Placeholder image](https://placehold.co/600x300/png?text=md2web+Image+Test)

## 8.2 Image with Title

![Sample image](https://placehold.co/400x200/png?text=Sample+Image "Sample image title")

## 8.3 Image with Alternative Text

![This text should be available when the image cannot load](https://example.com/nonexistent-image.png)

# 9. HTML Elements Inside Markdown

## 9.1 Basic HTML

<div>
    <h3>HTML Heading</h3>
    <p>This paragraph uses HTML tags inside Markdown.</p>
</div>

## 9.2 HTML Formatting

<p>This is <strong>bold HTML text</strong>.</p>

<p>This is <em>italic HTML text</em>.</p>

<p>This is <mark>highlighted HTML text</mark>.</p>

## 9.3 HTML Details and Summary

<details>
    <summary>Click to expand</summary>

    This is hidden content that can be expanded in a browser.

    It contains multiple paragraphs.

</details>

## 9.4 HTML Superscript and Subscript

Water: H<sub>2</sub>O

Einstein's equation: E = mc<sup>2</sup>

## 9.5 HTML Progress

<progress value="75" max="100">75%</progress>

# 10. Special Characters and Escaping

## 10.1 Common Special Characters

Copyright: &copy;

Registered: &reg;

Trademark: &trade;

Less than: &lt;

Greater than: &gt;

Ampersand: &amp;

Non-breaking space: Hello&nbsp;World

## 10.2 Escaped Markdown Characters

\*This should not be italicized\*

\*_This should not be bold\*_

\# This should not become a heading

\`This should not become inline code\`

\\ Backslash character

## 10.3 Symbols and Unicode

- Check mark: ✓
- Cross mark: ✗
- Arrow: →
- Infinity: ∞
- Pi: π
- Copyright: ©
- Currency: ₱ $ € ¥
- Emoji: 😀 🚀 💻 📚 🎉

# 11. Footnotes and Extended Markdown

Here is a sentence with a footnote reference.[^1]

Another sentence with a second footnote.[^2]

[^1]: This is the first footnote.

[^2]: This is the second footnote.

# 12. Nested and Combined Elements

> ## Project Checklist
>
> The following items are part of the development process:
>
> - [x] Create the project structure.
> - [x] Implement Markdown parsing.
> - [ ] Improve mathematical rendering.
> - [ ] Test HTML output.
>
> Example command:
>
> ```bash
> go build -o md2web .
> ```

# 13. Long Content and Wrapping Tests

This paragraph is intentionally long to test how the generated HTML handles long lines and text wrapping. It contains multiple words and sentences without manual line breaks, allowing us to observe whether the content remains within the document boundaries on desktop screens, tablets, and mobile devices.

HereIsAnExtremelyLongWordWithoutAnySpacesToTestWhetherTheBrowserCanHandleLongUnbrokenTextWithoutBreakingTheEntirePageLayoutOrCreatingAnUnwantedHorizontalScrollbar1234567890ABCDEFGHIJKLMNOPQRSTUVWXYZ.

https://example.com/a/very/long/path/that/can/be/used/to/test/how/long/urls/are/handled/by/the/generated/html/document/without/causing/layout/problems

# 14. Empty and Minimal Elements

A paragraph containing only a single word.

A paragraph containing a single character: A

A paragraph containing only a number: 12345

A paragraph containing punctuation: ! ? . , ; : ...

---

# 15. Conclusion

If all sections of this document render correctly, **md2web** has successfully handled a broad collection of Markdown syntax and embedded content.

However, successful rendering of this sample does not guarantee complete CommonMark or GFM compatibility. Some features may require additional parser extensions, custom rendering, or CSS support.

**End of md2web Markdown stress test.**
