# Belajar Golang Dasar (Go Fundamentals)

A collection of basic Go (Golang) exercises and code examples covering core programming concepts, from variables and functions to structs, methods, and interfaces.

## 📋 Table of Contents
- [Prerequisites](#-prerequisites)
- [Project Structure & Topics Covered](#-project-structure--topics-covered)
- [How to Run](#-how-to-run)
- [Key Go Rules Learned](#-key-go-rules-learned)

## 🛠 Prerequisites
- [Go](https://go.dev) (version 1.18 or higher recommended)
- A code editor such as [VS Code](https://visualstudio.com) with the official Go extension

## 📚 Project Structure & Topics Covered

This repository contains hands-on practice files for the following Go fundamentals:

1. **Variables & Data Types**
   - Explicit declarations (`var`) vs. short variable declarations (`:=`)
   - Basic types: `int`, `float32`, `string` (including multiline raw strings), and `bool`
2. **Constants & `iota`**
   - Single and grouped `const` declarations
   - Auto-incrementing enumerators using `iota`
3. **Operators**
   - Arithmetic operators (`+`, `%`)
   - Comparison operators (`<`, `==`)
   - Logical operators (`&&`, `||`, `!`)
4. **Functions**
   - Basic functions, parameters, and return values
   - Multiple return values and named return values
   - Anonymous functions
5. **Pointers**
   - Memory addresses (`&`) and dereferencing (`*`)
   - Pass-by-value vs. pass-by-reference
   - Allocating pointers with `new()`
6. **Data Structures (Arrays, Slices, & Maps)**
   - Fixed-size arrays vs. dynamic slices (`append`, slicing syntax)
   - Key-value pairs with `map` and existence checks (`val, ok`)
7. **Structs**
   - Defining custom data types and initializing fields
   - Nested structs and modifying struct fields via pointers
8. **Methods**
   - Attaching functions to structs
   - Value receivers vs. pointer receivers
9. **Interfaces**
   - Implicit interface implementation (polymorphism)
   - Empty interfaces (`interface{}`) for handling dynamic types

## 🚀 How to Run

1. Clone this repository:
   ```bash
   git clone https://github.com
   cd your-repo-name
   ```

2. Run any Go file directly using the `go run` command:
   ```bash
   go run main.go
   ```

## 💡 Key Go Rules Learned
- Every standalone executable file must start with `package main` and include a single `func main()` entry point.
- Unused local variables cause a compile-time error in Go.
- The `:=` operator is strictly for declaring **new** variables; use `=` when reassigning existing ones.
- Named functions and `type` definitions must be declared outside `func main()`.
