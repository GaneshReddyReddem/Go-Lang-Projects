Use the following sample data in Member Service GraphiQL to test **Create, Read, Update, Delete, pagination, filtering, sorting, and combinations**.

Open: `http://localhost:8082/graphql`

## **1. Create members**

Run the following mutation separately for each member.

**Member 1 – Ganesh**

```
mutation {
  createMember(input: {
    name: "Ganesh"
    age: 24
    email: "ganesh@example.com"
    phoneNumber: "9876543210"
    password: "Ganesh@123"
  }) {
    id
    name
    username
    age
    email
    phoneNumber
  }
}
```

**Member 2 – Rahul**

```
mutation {
  createMember(input: {
    name: "Rahul"
    age: 22
    email: "rahul@example.com"
    phoneNumber: "9876543211"
    password: "Rahul@123"
  }) {
    id
    name
    username
    age
    email
    phoneNumber
  }
}
```

**Member 3 – Priya**

```
mutation {
  createMember(input: {
    name: "Priya"
    age: 23
    email: "priya@example.com"
    phoneNumber: "9876543212"
    password: "Priya@123"
  }) {
    id
    name
    username
    age
    email
    phoneNumber
  }
}
```

**Member 4 – Kiran**

```
mutation {
  createMember(input: {
    name: "Kiran"
    age: 25
    email: "kiran@example.com"
    phoneNumber: "9876543213"
    password: "Kiran@123"
  }) {
    id
    name
    username
    age
    email
    phoneNumber
  }
}
```

**Member 5 – Suresh**

```
mutation {
  createMember(input: {
    name: "Suresh"
    age: 22
    email: "suresh@example.com"
    phoneNumber: "9876543214"
    password: "Suresh@123"
  }) {
    id
    name
    username
    age
    email
    phoneNumber
  }
}
```

**Member 6 – Anjali**

```
mutation {
  createMember(input: {
    name: "Anjali"
    age: 24
    email: "anjali@example.com"
    phoneNumber: "9876543215"
    password: "Anjali@123"
  }) {
    id
    name
    username
    age
    email
    phoneNumber
  }
}
```

## **2. Read – Get one member**

Replace `1` with an existing member ID if necessary.

```
query {
  member(id: 1) {
    id
    name
    username
    age
    email
    phoneNumber
    createdAt
    updatedAt
  }
}
```

## **3. Read – Get all members**

```
query {
  members {
    data {
      id
      name
      age
      email
      phoneNumber
    }
    totalRecords
    page
    limit
    totalPages
  }
}
```

## **4. Pagination**

**Page 1 – Two members**

```
query {
  members(page: 1, limit: 2) {
    data {
      id
      name
    }
    totalRecords
    page
    limit
    totalPages
  }
}
```

**Page 2 – Two members**

```
query {
  members(page: 2, limit: 2) {
    data {
      id
      name
    }
    totalRecords
    page
    limit
    totalPages
  }
}
```

## **5. Filtering**

**Filter by name**

```
query {
  members(name: "Ganesh") {
    data {
      id
      name
      age
    }
    totalRecords
  }
}
```

**Filter by age**

```
query {
  members(age: 22) {
    data {
      id
      name
      age
    }
    totalRecords
  }
}
```

**Filter by email**

```
query {
  members(email: "rahul") {
    data {
      id
      name
      email
    }
    totalRecords
  }
}
```

**Filter by phone number**

```
query {
  members(phoneNumber: "9876543215") {
    data {
      id
      name
      phoneNumber
    }
    totalRecords
  }
}
```

## **6. Sorting**

**Sort by name – ascending**

```
query {
  members(sortBy: "name", sortOrder: "ASC") {
    data {
      id
      name
    }
  }
}
```

**Sort by age – descending**

```
query {
  members(sortBy: "age", sortOrder: "DESC") {
    data {
      id
      name
      age
    }
  }
}
```

**Sort by email – ascending**

```
query {
  members(sortBy: "email", sortOrder: "ASC") {
    data {
      id
      name
      email
    }
  }
}
```

## **7. Combined testing**

These are particularly important because they verify that filtering, sorting, and pagination work together.

**Combination 1: Age filter + sorting**

```
query {
  members(
    age: 24
    sortBy: "name"
    sortOrder: "ASC"
  ) {
    data {
      id
      name
      age
    }
    totalRecords
  }
}
```

**Combination 2: Name filter + pagination + sorting**

```
query {
  members(
    name: "a"
    page: 1
    limit: 2
    sortBy: "name"
    sortOrder: "DESC"
  ) {
    data {
      id
      name
      age
    }
    totalRecords
    page
    limit
    totalPages
  }
}
```

**Combination 3: Age filter + email filter + pagination + sorting**

```
query {
  members(
    age: 24
    email: "example.com"
    page: 1
    limit: 5
    sortBy: "name"
    sortOrder: "ASC"
  ) {
    data {
      id
      name
      age
      email
    }
    totalRecords
    page
    limit
    totalPages
  }
}
```

## **8. Update member**

Replace `id: 1` with an existing ID.

```
mutation {
  updateMember(
    id: 1
    input: {
      name: "Ganesh Reddy"
      age: 25
      email: "ganeshreddy@example.com"
      phoneNumber: "9876543216"
    }
  ) {
    id
    name
    username
    age
    email
    phoneNumber
    updatedAt
  }
}
```

Test password update separately:

```
mutation {
  updateMember(
    id: 1
    input: {
      name: "Ganesh Reddy"
      age: 25
      email: "ganeshreddy@example.com"
      phoneNumber: "9876543216"
      password: "NewPassword@123"
    }
  ) {
    id
    name
    email
  }
}
```

## **9. Delete member**

Use an existing member ID.

```
mutation {
  deleteMember(id: 6)
}
```

## **Testing checklist**

**Member Service GraphQL verification**

Create all six members

Get member by ID

Get all members

Pagination – pages 1 and 2

Filter by name

Filter by age

Filter by email

Filter by phone number

Sort by name ASC

Sort by age DESC

Filter + sorting

Filter + pagination + sorting

Update member details

Update password

Confirm password is never returned

Delete member

**Important:** our GraphQL schema uses `phoneNumber`, `sortBy`, and `sortOrder` as argument names. Use these exact names. The sample emails and phone numbers are fictional test data. If our database already contains members, use unique emails and names to avoid duplicate errors.
