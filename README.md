# Quadchecker

## Description

Quadchecker is a Go program that reads a shape from standard input
and determines which quad program (quadA, quadB, quadC, quadD, quadE)
generated it.

If the shape does not match any quad, it prints:

Not a quad function

All outputs end with a newline.
If more than one quad matches, they are printed alphabetically and separated by ` || `.

---

## Required Directory Structure

All files must be in the same directory when running the program.

Example:

$ ls -l
main.go
go.mod
quadA.go
quadB.go
quadC.go
quadD.go
quadE.go

After building, you should see:

quadA
quadB
quadC
quadD
quadE

quadchecker (optional if built)

---

## Step 1: Build the Quad Executables

If you have quad source files like quadA.go, quadB.go, etc,
build them using:

go build -o quadA quadA.go
go build -o quadB quadB.go
go build -o quadC quadC.go
go build -o quadD quadD.go
go build -o quadE quadE.go

This will create executable files:

quadA
quadB
quadC
quadD
quadE

Make sure they are in the same directory as main.go.

---

## Step 2: Run Quadchecker

You do NOT need to build quadchecker separately.
You can run it directly:

go run .

Or build it:

go build -o quadchecker

Then run:

./quadchecker

---

## How to Test

### If it's quadA

$ ./quadA 3 3 | go run .
[quadA] [3] [3]

---

### If it's quadC 1 1

$ ./quadC 1 1 | go run .
[quadC] [1] [1] || [quadD] [1] [1] || [quadE] [1] [1]

---

### If it's quadC 1 2

$ ./quadE 1 2 | go run .
[quadC] [1] [2] || [quadE] [1] [2]

---

### If it is not a quad function

$ echo 0 0 | go run .
Not a quad function

$ echo -n "o--o"$'\n'"|"$'\n'"o" | go run .
Not a quad function

---

## Important Notes

- All quad executables must be in the same directory.
- Multiple matches are printed alphabetically.
- Output must match exactly and end with a newline.
- If no quad matches, the program prints:

Not a quad function