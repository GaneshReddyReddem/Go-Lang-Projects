package types

import "github.com/graphql-go/graphql"

// BookType defines the fields exposed by the Book GraphQL API.
var BookType = graphql.NewObject(graphql.ObjectConfig{
	Name: "Book",
	Fields: graphql.Fields{
		"id": &graphql.Field{
			Type: graphql.ID,
		},
		"title": &graphql.Field{
			Type: graphql.String,
		},
		"author": &graphql.Field{
			Type: graphql.String,
		},
		"isbn": &graphql.Field{
			Type: graphql.String,
		},
		"category": &graphql.Field{
			Type: graphql.String,
		},
		"publisher": &graphql.Field{
			Type: graphql.String,
		},
		"total_copies": &graphql.Field{
			Type: graphql.Int,
		},
		"available_copies": &graphql.Field{
			Type: graphql.Int,
		},
		"description": &graphql.Field{
			Type: graphql.String,
		},
	},
})
