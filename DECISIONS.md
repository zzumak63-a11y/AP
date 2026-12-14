# DECISIONS

(TODO: answer each question in 3–6 sentences, in your own words. Name your files, functions and results.)

## 1. Map vs slice
Library keeps books in a map, BankAccount keeps transactions in a slice. Why does each fit? What gets worse if swapped?

## 2. Pointer receiver
Name one method that must have a pointer receiver. What goes wrong with a value receiver, and how did you check it?

## 3. Interface in Company
How does ListEmployees print the right details for each kind without knowing the concrete type?

## 4. Change request (describe, do not implement)
The library must list available books in the order they were added. What changes in types and methods, and why?

## 5. Checkpoint
What did your reviewer find, and what did you change after it (or why nothing)? (If you missed the practice, write that you did a self-check.)


## Checkpoint – week 2 practice, 14.12.2026

Zhalgas, SE-2506. Reviewer: Nurali.

### Summary

- Ping-pong: answered 2 card(s) (✓ 2, ~ 0, ✗ 0), asked or judged 3.
- Sabotage: found the bug in 0:23, 0 hint(s) – Lost side.
- Change race: Employees in order – 3/3 tests in 5:51.
- Recall: 5 of 5 answers about my code exactly right.

### Official check (A1 handout)

| #   | Check                | Result | Note |
| --- | -------------------- | ------ | ---- |
| 1   | go run, menu, go vet | Passed | –    |
| 2   | Library errors       | Passed | –    |
| 3   | Shapes 3-4-5         | Passed | –    |
| 4   | Bank edge cases      | Passed | –    |

- The clearest name, and why: ListAvailableBooks — clearly states both the action (listing) and the filtered result (available books).
- The least clear name, and why: tmp in Withdraw — too generic; doesn't show what value it holds (e.g., newBalance, updatedAmount, or err).

#### Requirements sweep

| ID  | Requirement                                                                       | Result | Note |
| --- | --------------------------------------------------------------------------------- | ------ | ---- |
| P1  | Four lowercase packages; only main.go has package main                            | OK     | –    |
| P2  | go run . works and go vet ./... is clean                                          | OK     | –    |
| L1  | Book has ID (string), Title, Author, IsBorrowed (bool)                            | OK     | –    |
| L2  | Library keeps a map[string]Book; NewLibrary() *Library makes the map              | OK     | –    |
| L3  | AddBook refuses a duplicate ID                                                    | OK     | –    |
| L4  | BorrowBook refuses a missing or already borrowed book                             | OK     | –    |
| L5  | ReturnBook refuses a missing or not borrowed book                                 | OK     | –    |
| L6  | ListAvailableBooks shows only books that are not borrowed                         | OK     | –    |
| L7  | Menu: Add, Borrow, Return, List available, Back                                   | OK     | –    |
| S1  | Shape interface with Area() and Perimeter() (float64)                             | OK     | –    |
| S2  | Rectangle, Circle, Square, Triangle implement Shape; triangle uses Heron          | OK     | –    |
| S3  | One []Shape loop prints type, area, perimeter with 2 decimals                     | OK     | –    |
| C1  | Employee interface with GetDetails() string                                       | OK     | –    |
| C2  | FullTimeEmployee and PartTimeEmployee both implement Employee                     | OK     | –    |
| C3  | Company keeps map[uint64]Employee; NewCompany() *Company                          | OK     | –    |
| C4  | AddEmployee refuses a duplicate ID                                                | OK     | –    |
| C5  | ListEmployees prints the details of every employee                                | OK     | –    |
| B1  | BankAccount has AccountNumber, HolderName, Balance (float64), a transaction slice | OK     | –    |
| B2  | Deposit refuses 0 and negative amounts                                            | OK     | –    |
| B3  | Withdraw refuses 0, negative and more than the balance                            | OK     | –    |
| B4  | GetBalance() returns the balance                                                  | OK     | –    |
| B5  | Only successful operations go into the history                                    | OK     | –    |
| B6  | Menu: Deposit, Withdraw, Balance, Transaction history, Back                       | OK     | –    |

### Fix before Sunday 23:59

Nothing found in class.

### Ping-pong cards I answered

| Card                    | Req. | Topic      | Result | My prediction | Did what A1 asks |
| ----------------------- | ---- | ---------- | ------ | ------------- | ---------------- |
| Which GetDetails?       | C5   | Interfaces | ✓      | –             | yes              |
| Why a map, why a slice? | L2   | Maps       | ✓      | –             | yes              |

### Recall – my code from memory

| Question                                                                       | My answer                                               | Result |
| ------------------------------------------------------------------------------ | ------------------------------------------------------- | ------ |
| The exact name and type of the field where BankAccount keeps its transactions. | transactions []Transaction                              | ✓      |
| The exact error message when you borrow a book that does not exist.            | "book not found"                                        | ✓      |
| Which of your BankAccount methods have a pointer receiver?                     | Deposit and Withdraw                                    | ✓      |
| How does your Shapes loop print the type name (Rectangle, Circle…)?            | Using fmt.Printf("%T", shape)                           | ✓      |
| Key type and value type of the map in Company.                                 | Key type: uint64 (or int / string — ID of the employee) | ✓      |

### To revise before the Defence Quiz

- Nothing marked weak today.

### What I changed after the checkpoint

(Write it here after you fix things, then commit.)
