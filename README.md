# go-reloaded

A simple text-processing tool written in Go that applies multiple text transformations as required by the 01 school project.

## Features implemented

- `(hex)` and `(bin)` → convert previous word from hexadecimal/binary to decimal  
- `(up)`, `(low)`, `(cap)` → change case of previous word  
- `(up, n)`, `(low, n)`, `(cap, n)` → apply to the last n words  
- Proper punctuation handling (no space before `.,!?:;`, space after, `...` and `!!` preserved)  
- Single quotes formatting: `' hello '` → `'hello'`, multi-word quotes supported  
- Automatic `a` → `an` before vowels and `h` (case-sensitive: `A` → `An`)  

## Usage

```bash
go run . samole.txt result.txt