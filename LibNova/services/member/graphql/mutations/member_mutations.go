package mutations

import (
	"lms/services/member/graphql/resolver"
	"lms/services/member/graphql/types"

	"github.com/graphql-go/graphql"
)

// NewMemberMutations creates all Member GraphQL mutation fields.
func NewMemberMutations(memberResolver *resolver.MemberResolver) graphql.Fields {
	return graphql.Fields{
		// Create a new member.
		"createMember": &graphql.Field{
			Type: types.MemberType,
			Args: graphql.FieldConfigArgument{
				"input": &graphql.ArgumentConfig{
					Type: graphql.NewNonNull(types.CreateMemberInput),
				},
			},
			Resolve: memberResolver.CreateMember,
		},

		// Update an existing member.
		"updateMember": &graphql.Field{
			Type: types.MemberType,
			Args: graphql.FieldConfigArgument{
				"id": &graphql.ArgumentConfig{
					Type: graphql.NewNonNull(graphql.Int),
				},
				"input": &graphql.ArgumentConfig{
					Type: graphql.NewNonNull(types.UpdateMemberInput),
				},
			},
			Resolve: memberResolver.UpdateMember,
		},

		// Delete an existing member.
		"deleteMember": &graphql.Field{
			Type: graphql.NewNonNull(graphql.Boolean),
			Args: graphql.FieldConfigArgument{
				"id": &graphql.ArgumentConfig{
					Type: graphql.NewNonNull(graphql.Int),
				},
			},
			Resolve: memberResolver.DeleteMember,
		},
	}
}
