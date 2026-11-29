package types

import "github.com/graphql-go/graphql"

// MemberType defines the fields returned for a library member.
// Password and password hash are deliberately excluded.
var MemberType = graphql.NewObject(graphql.ObjectConfig{
	Name: "Member",
	Fields: graphql.Fields{
		"id": &graphql.Field{
			Type: graphql.NewNonNull(graphql.Int),
		},
		"name": &graphql.Field{
			Type: graphql.NewNonNull(graphql.String),
		},
		"username": &graphql.Field{
			Type: graphql.NewNonNull(graphql.String),
		},
		"age": &graphql.Field{
			Type: graphql.NewNonNull(graphql.Int),
		},
		"email": &graphql.Field{
			Type: graphql.NewNonNull(graphql.String),
		},
		"phoneNumber": &graphql.Field{
			Type: graphql.NewNonNull(graphql.String),
		},
		"createdAt": &graphql.Field{
			Type: graphql.NewNonNull(graphql.String),
		},
		"updatedAt": &graphql.Field{
			Type: graphql.NewNonNull(graphql.String),
		},
	},
})

// CreateMemberInput defines the fields required to create a member.
var CreateMemberInput = graphql.NewInputObject(graphql.InputObjectConfig{
	Name: "CreateMemberInput",
	Fields: graphql.InputObjectConfigFieldMap{
		"name":        &graphql.InputObjectFieldConfig{Type: graphql.NewNonNull(graphql.String)},
		"age":         &graphql.InputObjectFieldConfig{Type: graphql.NewNonNull(graphql.Int)},
		"email":       &graphql.InputObjectFieldConfig{Type: graphql.NewNonNull(graphql.String)},
		"phoneNumber": &graphql.InputObjectFieldConfig{Type: graphql.NewNonNull(graphql.String)},
		"password":    &graphql.InputObjectFieldConfig{Type: graphql.NewNonNull(graphql.String)},
	},
})

// UpdateMemberInput defines the fields required to update a member.
// Password is optional so the existing password can be retained.
var UpdateMemberInput = graphql.NewInputObject(graphql.InputObjectConfig{
	Name: "UpdateMemberInput",
	Fields: graphql.InputObjectConfigFieldMap{
		"name":        &graphql.InputObjectFieldConfig{Type: graphql.NewNonNull(graphql.String)},
		"age":         &graphql.InputObjectFieldConfig{Type: graphql.NewNonNull(graphql.Int)},
		"email":       &graphql.InputObjectFieldConfig{Type: graphql.NewNonNull(graphql.String)},
		"phoneNumber": &graphql.InputObjectFieldConfig{Type: graphql.NewNonNull(graphql.String)},
		"password":    &graphql.InputObjectFieldConfig{Type: graphql.String},
	},
})

// MemberListType defines the paginated member list response.
var MemberListType = graphql.NewObject(graphql.ObjectConfig{
	Name: "MemberList",
	Fields: graphql.Fields{
		"data": &graphql.Field{
			Type: graphql.NewNonNull(graphql.NewList(graphql.NewNonNull(MemberType))),
		},
		"totalRecords": &graphql.Field{
			Type: graphql.NewNonNull(graphql.Int),
		},
		"page": &graphql.Field{
			Type: graphql.NewNonNull(graphql.Int),
		},
		"limit": &graphql.Field{
			Type: graphql.NewNonNull(graphql.Int),
		},
		"totalPages": &graphql.Field{
			Type: graphql.NewNonNull(graphql.Int),
		},
	},
})
