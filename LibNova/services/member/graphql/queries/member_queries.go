package queries

import (
	"lms/services/member/graphql/resolver"
	"lms/services/member/graphql/types"

	"github.com/graphql-go/graphql"
)

// NewMemberQueries creates all Member GraphQL query fields.
func NewMemberQueries(memberResolver *resolver.MemberResolver) graphql.Fields {
	return graphql.Fields{
		// Retrieve one member by ID.
		"member": &graphql.Field{
			Type: types.MemberType,
			Args: graphql.FieldConfigArgument{
				"id": &graphql.ArgumentConfig{
					Type: graphql.NewNonNull(graphql.Int),
				},
			},
			Resolve: memberResolver.GetMember,
		},

		// Retrieve members with optional filters and pagination.
		"members": &graphql.Field{
			Type: types.MemberListType,
			Args: graphql.FieldConfigArgument{
				"page": &graphql.ArgumentConfig{
					Type:         graphql.Int,
					DefaultValue: 1,
				},
				"limit": &graphql.ArgumentConfig{
					Type:         graphql.Int,
					DefaultValue: 10,
				},
				"name": &graphql.ArgumentConfig{
					Type: graphql.String,
				},
				"age": &graphql.ArgumentConfig{
					Type: graphql.Int,
				},
				"email": &graphql.ArgumentConfig{
					Type: graphql.String,
				},
				"phoneNumber": &graphql.ArgumentConfig{
					Type: graphql.String,
				},
				"sortBy": &graphql.ArgumentConfig{
					Type:         graphql.String,
					DefaultValue: "name",
				},
				"sortOrder": &graphql.ArgumentConfig{
					Type:         graphql.String,
					DefaultValue: "ASC",
				},
			},
			Resolve: memberResolver.GetMembers,
		},
	}
}
