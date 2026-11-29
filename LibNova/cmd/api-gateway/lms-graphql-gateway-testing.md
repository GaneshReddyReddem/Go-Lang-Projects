# Library Management System -- GraphQL Gateway Testing

## Book Service

### Create Book 1

``` json
{
  "query": "mutation { createBook(title: \"Learning Go\", author: \"John Smith\", isbn: \"9781234567890\", category: \"Programming\", publisher: \"Tech Publications\", total_copies: 10, description: \"A beginner-friendly Go programming book\") { id title author isbn category publisher total_copies available_copies description } }"
}
```

### Create Book 2

``` json
{
  "query": "mutation { createBook(title: \"Mastering PostgreSQL\", author: \"Robert Brown\", isbn: \"9781234567891\", category: \"Database\", publisher: \"Data Books\", total_copies: 8, description: \"Learn PostgreSQL fundamentals\") { id title author isbn category publisher total_copies available_copies description } }"
}
```

### Fetch All Books

``` json
{
  "query": "query { books { books { id title author isbn category publisher total_copies available_copies description } total_records current_page page_size total_pages } }"
}
```

### Fetch Book by ID

``` json
{
  "query": "query { book(id: \"1\") { id title author isbn category publisher total_copies available_copies description } }"
}
```

### Book Pagination

``` json
{
  "query": "query { books(page: 1, limit: 5) { books { id title author } total_records current_page page_size total_pages } }"
}
```

### Filter Books

``` json
{
  "query": "query { books(title: \"Go\", author: \"John\", category: \"Programming\") { books { id title author category } total_records } }"
}
```

### Sort Books

``` json
{
  "query": "query { books(sort_by: \"title\", sort_order: \"asc\") { books { id title author } } }"
}
```

### Filter, Sort, and Paginate Books

``` json
{
  "query": "query { books(title: \"Go\", author: \"John\", category: \"Programming\", sort_by: \"title\", sort_order: \"asc\", page: 1, limit: 5) { books { id title author category } total_records current_page page_size total_pages } }"
}
```

### Update Book

``` json
{
  "query": "mutation { updateBook(id: \"1\", title: \"Learning Go Updated\", author: \"John Smith\", isbn: \"9781234567890\", category: \"Programming\", publisher: \"Updated Publications\", total_copies: 12, description: \"Updated Go programming book\") { id title author isbn category publisher total_copies available_copies description } }"
}
```

## Member Service

### Create Member 1

``` json
{
  "query": "mutation { createMember(input: { name: \"Ganesh\", age: 24, email: \"ganesh@example.com\", phoneNumber: \"9876543210\", password: \"Ganesh@123\" }) { id name username age email phoneNumber } }"
}
```

### Create Member 2

``` json
{
  "query": "mutation { createMember(input: { name: \"Rahul\", age: 22, email: \"rahul@example.com\", phoneNumber: \"9876543211\", password: \"Rahul@123\" }) { id name username age email phoneNumber } }"
}
```

### Create Member 3

``` json
{
  "query": "mutation { createMember(input: { name: \"Priya\", age: 23, email: \"priya@example.com\", phoneNumber: \"9876543212\", password: \"Priya@123\" }) { id name username age email phoneNumber } }"
}
```

### Create Member 4

``` json
{
  "query": "mutation { createMember(input: { name: \"Kiran\", age: 25, email: \"kiran@example.com\", phoneNumber: \"9876543213\", password: \"Kiran@123\" }) { id name username age email phoneNumber } }"
}
```

### Create Member 5

``` json
{
  "query": "mutation { createMember(input: { name: \"Suresh\", age: 22, email: \"suresh@example.com\", phoneNumber: \"9876543214\", password: \"Suresh@123\" }) { id name username age email phoneNumber } }"
}
```

### Create Member 6

``` json
{
  "query": "mutation { createMember(input: { name: \"Anjali\", age: 24, email: \"anjali@example.com\", phoneNumber: \"9876543215\", password: \"Anjali@123\" }) { id name username age email phoneNumber } }"
}
```

### Fetch All Members

``` json
{
  "query": "query { members { data { id name username age email phoneNumber } totalRecords page limit totalPages } }"
}
```

### Fetch Member by ID

``` json
{
  "query": "query { member(id: 1) { id name username age email phoneNumber createdAt updatedAt } }"
}
```

### Member Pagination

``` json
{
  "query": "query { members(page: 1, limit: 2) { data { id name age } totalRecords page limit totalPages } }"
}
```

### Filter Members

``` json
{
  "query": "query { members(name: \"Ganesh\", age: 24, email: \"example.com\", phoneNumber: \"9876543210\") { data { id name age email phoneNumber } totalRecords } }"
}
```

### Sort Members

``` json
{
  "query": "query { members(sortBy: \"name\", sortOrder: \"ASC\") { data { id name age email } } }"
}
```

### Filter, Sort, and Paginate Members

``` json
{
  "query": "query { members(age: 24, email: \"example.com\", page: 1, limit: 5, sortBy: \"name\", sortOrder: \"ASC\") { data { id name age email phoneNumber } totalRecords page limit totalPages } }"
}
```

### Update Member Details

``` json
{
  "query": "mutation { updateMember(id: 1, input: { name: \"Ganesh Reddy\", age: 25, email: \"ganeshreddy@example.com\", phoneNumber: \"9876543216\" }) { id name username age email phoneNumber updatedAt } }"
}
```

### Update Member Password

``` json
{
  "query": "mutation { updateMember(id: 1, input: { name: \"Ganesh Reddy\", age: 25, email: \"ganeshreddy@example.com\", phoneNumber: \"9876543216\", password: \"NewPassword@123\" }) { id name email } }"
}
```

## Borrowing Service

### Borrow Book for Member 1

``` json
{
  "query": "mutation { borrowBook(input: { bookId: 1, memberId: 1 }) { success message data { id bookId memberId borrowDate dueDate returnDate status } } }"
}
```

### Borrow Book for Member 2

``` json
{
  "query": "mutation { borrowBook(input: { bookId: 4, memberId: 2 }) { success message data { id bookId memberId status } } }"
}
```

### Borrow Book for Member 3

``` json
{
  "query": "mutation { borrowBook(input: { bookId: 1, memberId: 3 }) { success message data { id bookId memberId status } } }"
}
```

### Fetch All Borrowing Records

``` json
{
  "query": "query { borrowings { success message total page totalPages limit data { id bookId memberId borrowDate dueDate returnDate status } } }"
}
```

### Fetch Borrowing by ID

``` json
{
  "query": "query { borrowing(id: \"1\") { id bookId memberId borrowDate dueDate returnDate status createdAt updatedAt } }"
}
```

### Borrowing Pagination

``` json
{
  "query": "query { borrowings(filter: { page: 1, limit: 2 }) { total page totalPages limit data { id bookId memberId status } } }"
}
```

### Filter Borrowings by Book ID

``` json
{
  "query": "query { borrowings(filter: { bookId: 1 }) { total data { id bookId memberId status } } }"
}
```

### Filter Borrowings by Member ID

``` json
{
  "query": "query { borrowings(filter: { memberId: 1 }) { total data { id bookId memberId status } } }"
}
```

### Filter Borrowings by Status

``` json
{
  "query": "query { borrowings(filter: { status: \"borrowed\" }) { total data { id bookId memberId status } } }"
}
```

### Sort Borrowings

``` json
{
  "query": "query { borrowings(filter: { sortBy: \"id\", sortOrder: \"DESC\" }) { data { id bookId memberId borrowDate status } } }"
}
```

### Filter, Sort, and Paginate Borrowings

``` json
{
  "query": "query { borrowings(filter: { bookId: 1, status: \"borrowed\", page: 1, limit: 5, sortBy: \"id\", sortOrder: \"DESC\" }) { total page totalPages limit data { id bookId memberId borrowDate dueDate status } } }"
}
```

### Return Book

``` json
{
  "query": "mutation { returnBook(id: \"1\") { success message data { id bookId memberId borrowDate dueDate returnDate status } } }"
}
```

## Gateway Testing Checklist

### Book Service

-   [ ] Create books
-   [ ] Fetch all books
-   [ ] Fetch book by ID
-   [ ] Pagination
-   [ ] Filtering
-   [ ] Sorting
-   [ ] Combined filtering, sorting, and pagination
-   [ ] Update book

### Member Service

-   [ ] Create members
-   [ ] Fetch all members
-   [ ] Fetch member by ID
-   [ ] Pagination
-   [ ] Filtering
-   [ ] Sorting
-   [ ] Combined filtering, sorting, and pagination
-   [ ] Update member details
-   [ ] Update member password

### Borrowing Service

-   [ ] Borrow books
-   [ ] Fetch all borrowing records
-   [ ] Fetch borrowing by ID
-   [ ] Pagination
-   [ ] Filter by book ID
-   [ ] Filter by member ID
-   [ ] Filter by status
-   [ ] Sorting
-   [ ] Combined filtering, sorting, and pagination
-   [ ] Return book
