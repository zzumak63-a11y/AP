# Assignment 1 – Go Basics

## How to run

```
go run .
go vet ./...
```

Top menu: 1 Library, 2 Shapes, 3 Company, 4 Bank, 0 Exit.

## Sample sessions

### Library
```
=== Library ===
1. Add book 2. Borrow 3. Return 4. List available 0. Back
> 1
ID: B1
Title: The Go Programming Language
Author: Donovan
Book added.
> 1
ID: B1
Error: book with ID B1 already exists
> 2
ID: B7
Error: book B7 not found
```

### Shapes
```
Rectangle area: 12.00 perimeter: 14.00
Circle area: 3.14 perimeter: 6.28
Square area: 4.00 perimeter: 8.00
Triangle area: 6.00 perimeter: 12.00
```

### Company
```
Error: employee with ID 1 already exists
Full-time | ID: 1 | Name: Aigerim | Monthly salary: 500000.00
Part-time | ID: 2 | Name: Dauren | Rate: 2500.00 | Hours: 80.0 | Pay: 200000.00
```

### Bank
```
> 1
Amount: 0
Error: deposit amount must be greater than 0
> 1
Amount: 50
Deposit done.
> 2
Amount: 20
Withdraw done.
> 2
Amount: 100
Error: not enough money on the account
> 4
1. Deposit: +50.00
2. Withdraw: -20.00
```
