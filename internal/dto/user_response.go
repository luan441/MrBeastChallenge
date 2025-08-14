package dto

import "encoding/json"

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Name     string `json:"name"`
}

type NullableString string

func (ns *NullableString) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		*ns = ""
		return nil
	}
	return json.Unmarshal(b, (*string)(ns))
}

type Meta struct {
	ResultCount int            `json:"result_count"`
	NextToken   NullableString `json:"next_token"`
}

type UserResponse struct {
	Data []User `json:"data"`
	Meta Meta   `json:"meta"`
}
