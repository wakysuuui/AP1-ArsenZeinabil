# DECISIONS

**Important:** Read these answers, check that they match your final code, and rewrite them in your own words before submission. The assignment requires you to explain your own implementation.

## 1. Why does Library use a map and BankAccount use a slice?
In `library/library.go`, `Library.Books` is a `map[string]Book`, because each book has a unique ID and the program often needs to find a book directly by that ID. In `bank/bank.go`, `BankAccount.Transactions` is a slice because transactions are recorded one after another and their order is important. If the library used only a slice, finding a book by ID would require checking entries one by one. If the bank used a map, keeping the exact sequence of transactions would be less natural.

## 2. Which method needs a pointer receiver, and why?
`Deposit` and `Withdraw` in `bank/bank.go` use pointer receivers because they change the account's balance and append to its transaction slice. A value receiver would operate on a copy of the `BankAccount`, so changes to the balance would not update the original account. The menu checks this by displaying the balance and transaction history after successful operations.

## 3. How does Company print both employee types?
In `company/company.go`, the `Company.Employees` map stores values of the `Employee` interface. Both `FullTimeEmployee` and `PartTimeEmployee` implement `GetDetails() string`. `ListEmployees` loops through the map and calls `GetDetails()` on each interface value. Go dispatches the call to the method belonging to the actual employee type, so `ListEmployees` does not need to know the concrete type.

## 4. How would you list available books in insertion order?
I would add an ID slice, such as `BookOrder []string`, to the `Library` struct in `library/library.go`. `AddBook` would append the new book ID to this slice after successfully adding the book to the map. `ListAvailableBooks` would loop through `BookOrder` and look up each book in the map, adding only books that are not borrowed. The map would still provide lookup by ID, while the slice would preserve insertion order.

## 5. Checkpoint
If I did not receive a classmate review, I performed a self-check using the five checks from the assignment PDF. I checked that `go run .` starts, that the library rejects duplicate and missing IDs, that the 3-4-5 triangle gives area 6.00 and perimeter 12.00, and that invalid bank operations are rejected without entering transaction history. I also ran `go vet ./...`. **Update this paragraph with the actual result of your checks and any changes you make.**
