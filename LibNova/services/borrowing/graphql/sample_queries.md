Below are the **GraphQL CRUD, pagination, filtering, sorting, and combined-query examples** for your Borrowing Service.

Open: `http://localhost:8083/graphql`
Create 8 members, 10 books atleast...
## **1. CREATE – Borrow a book**

**Borrow Book 1 for Member 1**

```
mutation {
  borrowBook(input: {
    bookId: 1
    memberId: 1
  }) {
    success
    message
    data {
      id
      bookId
      memberId
      borrowDate
      dueDate
      returnDate
      status
    }
  }
}
```

**Borrow Book 4 for Member 2**

```
mutation {
  borrowBook(input: {
    bookId: 4
    memberId: 2
  }) {
    success
    message
    data {
      id
      bookId
      memberId
      status
    }
  }
}
```

**Borrow Book 1 for Member 3**

```
mutation {
  borrowBook(input: {
    bookId: 1
    memberId: 3
  }) {
    success
    message
    data {
      id
      bookId
      memberId
      status
    }
  }
}
```

**Borrow Book 4 for Member 4**

```
mutation {
  borrowBook(input: {
    bookId: 4
    memberId: 4
  }) {
    success
    message
    data {
      id
      bookId
      memberId
      status
    }
  }
}
```

## **2. READ – Get all borrowing records**

```
query {
  borrowings {
    success
    message
    total
    page
    totalPages
    limit
    data {
      id
      bookId
      memberId
      borrowDate
      dueDate
      returnDate
      status
    }
  }
}
```

## **3. READ – Get one borrowing record**

Replace `BORROWING_ID` with an ID returned by the create mutation.

```
query {
  borrowing(id: "BORROWING_ID") {
    id
    bookId
    memberId
    borrowDate
    dueDate
    returnDate
    status
    createdAt
    updatedAt
  }
}
```

## **4. UPDATE – Return a borrowed book**

Replace `BORROWING_ID` with an actual borrowing record ID.

```
mutation {
  returnBook(id: "BORROWING_ID") {
    success
    message
    data {
      id
      bookId
      memberId
      borrowDate
      dueDate
      returnDate
      status
    }
  }
}
```

## **5. DELETE – Delete a returned borrowing record**

Only use an ID belonging to a returned record.

```
mutation {
  deleteBorrowing(id: "BORROWING_ID") {
    success
    message
  }
}
```

## **6. Pagination queries**

**First page**

```
query {
  borrowings(filter: {
    page: 1
    limit: 2
  }) {
    total
    page
    totalPages
    limit
    data {
      id
      bookId
      memberId
      status
    }
  }
}
```

**Second page**

```
query {
  borrowings(filter: {
    page: 2
    limit: 2
  }) {
    total
    page
    totalPages
    limit
    data {
      id
      bookId
      memberId
      status
    }
  }
}
```

## **7. Filtering queries**

**Filter by Book ID 1**

```
query {
  borrowings(filter: {
    bookId: 1
  }) {
    total
    data {
      id
      bookId
      memberId
      status
    }
  }
}
```

**Filter by Book ID 4**

```
query {
  borrowings(filter: {
    bookId: 4
  }) {
    total
    data {
      id
      bookId
      memberId
      status
    }
  }
}
```

**Filter by Member ID 1**

```
query {
  borrowings(filter: {
    memberId: 1
  }) {
    total
    data {
      id
      bookId
      memberId
      status
    }
  }
}
```

**Filter by Member ID 8**

```
query {
  borrowings(filter: {
    memberId: 8
  }) {
    total
    data {
      id
      bookId
      memberId
      status
    }
  }
}
```

**Filter active borrowings**

```
query {
  borrowings(filter: {
    status: "borrowed"
  }) {
    total
    data {
      id
      bookId
      memberId
      status
    }
  }
}
```

**Filter returned borrowings**

```
query {
  borrowings(filter: {
    status: "returned"
  }) {
    total
    data {
      id
      bookId
      memberId
      status
    }
  }
}
```

## **8. Sorting queries**

**ID ascending**

```
query {
  borrowings(filter: {
    sortBy: "id"
    sortOrder: "ASC"
  }) {
    data {
      id
      bookId
      memberId
    }
  }
}
```

**ID descending**

```
query {
  borrowings(filter: {
    sortBy: "id"
    sortOrder: "DESC"
  }) {
    data {
      id
      bookId
      memberId
    }
  }
}
```

**Borrow date newest first**

```
query {
  borrowings(filter: {
    sortBy: "borrow_date"
    sortOrder: "DESC"
  }) {
    data {
      id
      borrowDate
      dueDate
      status
    }
  }
}
```

**Due date earliest first**

```
query {
  borrowings(filter: {
    sortBy: "due_date"
    sortOrder: "ASC"
  }) {
    data {
      id
      borrowDate
      dueDate
      status
    }
  }
}
```

## **9. Combined filtering + sorting + pagination**

These are particularly important to verify.

**Book 1 + borrowed status + ID descending + pagination**

```
query {
  borrowings(filter: {
    bookId: 1
    status: "borrowed"
    page: 1
    limit: 5
    sortBy: "id"
    sortOrder: "DESC"
  }) {
    total
    page
    totalPages
    limit
    data {
      id
      bookId
      memberId
      borrowDate
      dueDate
      status
    }
  }
}
```

**Book 4 + Member 2 + pagination + sorting**

```
query {
  borrowings(filter: {
    bookId: 4
    memberId: 2
    page: 1
    limit: 5
    sortBy: "borrow_date"
    sortOrder: "ASC"
  }) {
    total
    page
    totalPages
    limit
    data {
      id
      bookId
      memberId
      borrowDate
      status
    }
  }
}
```

**Member 1 + returned status + pagination + sorting**

```
query {
  borrowings(filter: {
    memberId: 1
    status: "returned"
    page: 1
    limit: 5
    sortBy: "return_date"
    sortOrder: "DESC"
  }) {
    total
    page
    totalPages
    limit
    data {
      id
      bookId
      memberId
      returnDate
      status
    }
  }
}
```

**All filters + pagination + sorting**

```
query {
  borrowings(filter: {
    bookId: 4
    memberId: 4
    status: "borrowed"
    page: 1
    limit: 2
    sortBy: "due_date"
    sortOrder: "ASC"
  }) {
    success
    message
    total
    page
    totalPages
    limit
    data {
      id
      bookId
      memberId
      borrowDate
      dueDate
      returnDate
      status
    }
  }
}
```

## **10. Validation queries**

**Invalid status**

```
query {
  borrowings(filter: {
    status: "pending"
  }) {
    total
    data {
      id
      status
    }
  }
}
```

**Invalid sorting field**

```
query {
  borrowings(filter: {
    sortBy: "invalid_field"
    sortOrder: "ASC"
  }) {
    total
    data {
      id
    }
  }
}
```

**Invalid sorting order**

```
query {
  borrowings(filter: {
    sortBy: "id"
    sortOrder: "INVALID"
  }) {
    total
    data {
      id
    }
  }
}
```

**Important:** The `borrowing(id: ...)` query and mutations use GraphQL `ID`, so pass the actual ID returned by a successful `borrowBook` query as a string. All examples assume the referenced books and members exist and that borrowing rules permit the operation.