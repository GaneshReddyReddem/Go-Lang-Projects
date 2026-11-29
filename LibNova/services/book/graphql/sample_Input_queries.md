# **Book Service – GraphQL Query Notes**

## **1. Create Book**

```
mutation {
  createBook(
    title: "Learning Go"
    author: "John Smith"
    isbn: "9781234567890"
    category: "Programming"
    publisher: "Tech Publications"
    total_copies: 10
    description: "A beginner-friendly Go programming book"
  ) {
    id
    title
    author
    isbn
    category
    publisher
    total_copies
    available_copies
    description
  }
}
```

## **2. Get All Books**

```
query {
  books {
    books {
      id
      title
      author
      isbn
      category
      total_copies
      available_copies
    }
    total_records
    current_page
    page_size
    total_pages
  }
}
```

## **3. Get Book By ID**

```
query {
  book(id: "1") {
    id
    title
    author
    isbn
    category
    publisher
    total_copies
    available_copies
    description
  }
}
```

## **4. Update Book**

```
mutation {
  updateBook(
    id: "1"
    title: "Learning Go - Updated"
    author: "John Smith"
    isbn: "9781234567890"
    category: "Programming"
    publisher: "Updated Publications"
    total_copies: 12
    description: "Updated book description"
  ) {
    id
    title
    author
    isbn
    category
    publisher
    total_copies
    available_copies
    description
  }
}
```

## **5. Delete Book**

```
mutation {
  deleteBook(id: "1")
}
```

## **6. Pagination**

**Page 1 – 10 records**

```
query {
  books(page: 1, limit: 10) {
    books {
      id
      title
      author
    }
    total_records
    current_page
    page_size
    total_pages
  }
}
```

**Page 2 – 5 records**

```
query {
  books(page: 2, limit: 5) {
    books {
      id
      title
      author
    }
    total_records
    current_page
    page_size
    total_pages
  }
}
```

## **7. Filter Books**

**Filter by title**

```
query {
  books(title: "Go") {
    books {
      id
      title
      author
    }
    total_records
  }
}
```

**Filter by author**

```
query {
  books(author: "John") {
    books {
      id
      title
      author
    }
    total_records
  }
}
```

**Filter by category**

```
query {
  books(category: "Programming") {
    books {
      id
      title
      category
    }
    total_records
  }
}
```

## **8. Sorting**

**Sort by title – Ascending**

```
query {
  books(sort_by: "title", sort_order: "asc") {
    books {
      id
      title
      author
    }
  }
}
```

**Sort by title – Descending**

```
query {
  books(sort_by: "title", sort_order: "desc") {
    books {
      id
      title
      author
    }
  }
}
```

**Sort by author**

```
query {
  books(sort_by: "author", sort_order: "asc") {
    books {
      id
      title
      author
    }
  }
}
```

## **9. Combined Filtering + Sorting + Pagination**

```
query {
  books(
    title: "Go"
    author: "John"
    category: "Programming"
    sort_by: "title"
    sort_order: "asc"
    page: 1
    limit: 10
  ) {
    books {
      id
      title
      author
      category
    }
    total_records
    current_page
    page_size
    total_pages
  }
}
```

## **10. GraphQL Schema Introspection**

**Root Query and Mutation types**

```
{
  __schema {
    queryType {
      name
    }
    mutationType {
      name
    }
  }
}
```

**Book type fields**

```
{
  __type(name: "Book") {
    name
    fields {
      name
      type {
        kind
        name
      }
    }
  }
}
```

**Mutation fields and arguments**

```
{
  __type(name: "BookMutation") {
    name
    fields {
      name
      args {
        name
        type {
          kind
          name
          ofType {
            kind
            name
          }
        }
      }
    }
  }
}
```

Note: These examples use the Book Service GraphQL schema we inspected. Pagination, filtering and sorting arguments are optional; combined filtering, sorting and pagination can be used together.