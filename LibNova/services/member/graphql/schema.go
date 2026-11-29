package graphqlapi

import (
	"lms/services/member/graphql/mutations"
	"lms/services/member/graphql/queries"
	"lms/services/member/graphql/resolver"
	memberService "lms/services/member/service"

	"github.com/graphql-go/graphql"
)

// NewSchema creates the complete Member GraphQL schema.
func NewSchema(memberSvc memberService.Service) (graphql.Schema, error) {
	// Create the resolver using the existing Member Service.
	memberResolver := resolver.NewMemberResolver(memberSvc)

	// Create the root query object.
	queryType := graphql.NewObject(graphql.ObjectConfig{
		Name:   "MemberQuery",
		Fields: queries.NewMemberQueries(memberResolver),
	})

	// Create the root mutation object.
	mutationType := graphql.NewObject(graphql.ObjectConfig{
		Name:   "MemberMutation",
		Fields: mutations.NewMemberMutations(memberResolver),
	})

	// Combine queries and mutations into one schema.
	return graphql.NewSchema(graphql.SchemaConfig{
		Query:    queryType,
		Mutation: mutationType,
	})
}
