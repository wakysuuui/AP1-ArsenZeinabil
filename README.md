# Assignment 1 – Go Basics

## Requirements
- Go 1.22 or newer
- Git

## Run
Open a terminal in the `assignment1` folder and run:

```bash
go run .
```

Check formatting and static analysis:

```bash
gofmt -w .
go vet ./...
```

## Exercises
1. **Library** – add, borrow, return and list available books.
2. **Shapes** – demonstrates the `Shape` interface with Rectangle, Circle, Square and Triangle.
3. **Company** – stores full-time and part-time employees through the `Employee` interface.
4. **Bank** – deposits, withdrawals, balance and successful transaction history.

## Sample sessions

### Library
```text
=== Assignment 1: Go Basics ===
1. Library
2. Shapes
3. Company
4. Bank
0. Exit
Choose an exercise: 1

=== Library ===
1. Add book
2. Borrow book
3. Return book
4. List available books
0. Back
Choose: 1
ID: B1
Title: The Go Programming Language
Author: Donovan
Book added.
```

### Shapes
```text
Rectangle   area: 12.00   perimeter: 14.00
Circle      area: 3.14    perimeter: 6.28
Square      area: 4.00    perimeter: 8.00
Triangle    area: 6.00    perimeter: 12.00
```

### Company
```text
Full-time | ID: 1 | Name: Ayan | Monthly salary: 350000.00
Part-time | ID: 2 | Name: Dana | Hourly rate: 2500.00 | Hours: 60.00 | Total: 150000.00
```

### Bank
```text
=== Bank ===
1. Deposit
2. Withdraw
3. Balance
4. Transaction history
0. Back
Choose: 1
Amount: 1000
Deposit successful.
```

## Notes
The library uses a map keyed by book ID. The bank uses a slice because transaction order matters. Company employees are stored behind an interface so each concrete employee type can provide its own details.
