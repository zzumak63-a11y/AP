# DECISIONS

## 1. Map vs slice
Library keeps books in a map because I look up a book by its ID many times (borrow, return, search), and a map finds it directly without checking every book. BankAccount keeps transactions in a slice in bank.go because a history is a list where order matters and I only add to the end and read it from the start. If I swapped them, the library would need a loop through all books for every lookup, which gets slower when there are many books. And the bank history in a map would lose its order, because Go gives map items in random order, so "History" would show transactions mixed up.

## 2. Pointer receiver
Deposit in bank.go must have a pointer receiver: func (a *BankAccount) Deposit(...). With a value receiver, Go passes a copy of the account, so a.Balance += amount changes only the copy, and the real balance stays the same. I checked it by temporarily removing the * from Deposit, running the program, depositing 100 and looking at the balance: it was still 0.00. After I put the * back, the balance became 100.00. Withdraw has the same problem, so it also uses a pointer receiver.

## 3. Interface in Company
Company has an interface (for example Employee) with a method like Details() string. Every kind of employee (for example Manager and Developer) has its own Details method that returns the text with its own fields. ListEmployees goes through a slice of Employee values and calls Details() on each one. It does not need to know the concrete type, because Go calls the method of the real type that is stored inside the interface. So a new kind of employee can be added without changing ListEmployees.

## 4. Change request (describe, do not implement)
A map does not keep the order in which items were added, so I cannot use it alone for this. I would add a new field to the Library struct, a slice of book IDs (for example order []string). AddBook would add the ID to this slice in addition to putting the book in the map. The new method ListAvailableBooks would loop over the slice, take each book from the map by its ID and print it only if it is available. This keeps fast lookup by map and adds the order from the slice, and the other methods do not change.

## 5. Checkpoint
My reviewer Nurali found no problems in class: the official check (go run, go vet, library errors, shapes 3-4-5, bank edge cases) and the whole requirements sweep passed. In the recall part I answered 5 of 5 questions about my own code correctly. The only note was a naming one: I named tmp in Withdraw as the least clear name, because it does not show what it holds. I did not change the logic after the checkpoint.