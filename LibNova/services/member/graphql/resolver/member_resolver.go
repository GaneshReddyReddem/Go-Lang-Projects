package resolver

import (
	"fmt"

	"lms/services/member/dto"
	"lms/services/member/repository"
	memberService "lms/services/member/service"

	"github.com/graphql-go/graphql"
)

// MemberResolver connects GraphQL operations to the Member Service.
type MemberResolver struct {
	memberService memberService.Service
}

// NewMemberResolver creates a Member GraphQL resolver.
func NewMemberResolver(service memberService.Service) *MemberResolver {
	return &MemberResolver{
		memberService: service,
	}
}

// GetMember retrieves one member using the member ID.
func (r *MemberResolver) GetMember(p graphql.ResolveParams) (interface{}, error) {
	id := getInt(p.Args["id"])

	if id <= 0 {
		return nil, fmt.Errorf("member ID must be greater than zero")
	}

	return r.memberService.GetMember(uint(id))
}

// GetMembers retrieves members with filtering, sorting and pagination.
func (r *MemberResolver) GetMembers(p graphql.ResolveParams) (interface{}, error) {
	filter := repository.Filter{
		Page:        getInt(p.Args["page"]),
		Limit:       getInt(p.Args["limit"]),
		Name:        getString(p.Args["name"]),
		Email:       getString(p.Args["email"]),
		PhoneNumber: getString(p.Args["phoneNumber"]),
		SortBy:      getString(p.Args["sortBy"]),
		SortOrder:   getString(p.Args["sortOrder"]),
	}

	// Apply the optional age filter.
	if ageValue, exists := p.Args["age"]; exists && ageValue != nil {
		age := getInt(ageValue)
		filter.Age = &age
	}

	members, total, page, limit, err := r.memberService.ListMembers(filter)
	if err != nil {
		return nil, err
	}

	// Calculate the number of pages.
	totalPages := 0
	if limit > 0 && total > 0 {
		totalPages = int((total + int64(limit) - 1) / int64(limit))
	}

	return map[string]interface{}{
		"data":         members,
		"totalRecords": int(total),
		"page":         page,
		"limit":        limit,
		"totalPages":   totalPages,
	}, nil
}

// CreateMember creates a member through the Member Service.
func (r *MemberResolver) CreateMember(p graphql.ResolveParams) (interface{}, error) {
	input, ok := p.Args["input"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid member input")
	}

	request := dto.CreateMemberRequest{
		Name:        getString(input["name"]),
		Age:         getInt(input["age"]),
		Email:       getString(input["email"]),
		PhoneNumber: getString(input["phoneNumber"]),
		Password:    getString(input["password"]),
	}

	return r.memberService.CreateMember(request)
}

// UpdateMember updates a member through the Member Service.
func (r *MemberResolver) UpdateMember(p graphql.ResolveParams) (interface{}, error) {
	id := getInt(p.Args["id"])

	if id <= 0 {
		return nil, fmt.Errorf("member ID must be greater than zero")
	}

	input, ok := p.Args["input"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid member input")
	}

	request := dto.UpdateMemberRequest{
		Name:        getString(input["name"]),
		Age:         getInt(input["age"]),
		Email:       getString(input["email"]),
		PhoneNumber: getString(input["phoneNumber"]),
		Password:    getString(input["password"]),
	}

	return r.memberService.UpdateMember(uint(id), request)
}

// DeleteMember deletes a member through the Member Service.
func (r *MemberResolver) DeleteMember(p graphql.ResolveParams) (interface{}, error) {
	id := getInt(p.Args["id"])

	if id <= 0 {
		return false, fmt.Errorf("member ID must be greater than zero")
	}

	if err := r.memberService.DeleteMember(uint(id)); err != nil {
		return false, err
	}

	return true, nil
}

// getString safely converts a GraphQL value into a string.
func getString(value interface{}) string {
	result, _ := value.(string)
	return result
}

// getInt safely converts a GraphQL numeric value into an integer.
func getInt(value interface{}) int {
	switch number := value.(type) {
	case int:
		return number
	case int32:
		return int(number)
	case int64:
		return int(number)
	case float64:
		return int(number)
	default:
		return 0
	}
}
