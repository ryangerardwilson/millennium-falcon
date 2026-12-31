package c3po

import "github.com/ryangerardwilson/millennium-falcon/internal/bots/c3po/contract"

// All HTTP client and wire DTO types are generated from openapi/openapi.yaml
// into internal/bots/c3po/contract (AP-8, TY-9).
type (
	Client     = contract.Client
	Release    = contract.Release
	Page       = contract.Page
	Social     = contract.Social
	CrewMember = contract.CrewMember
	Landing    = contract.Landing
	Key        = contract.Key
	APIError   = contract.APIError
)
