package query

import "encoding/json"

type ESRequest struct {
	Query json.RawMessage `json:"query"`
}

func ConvertESQuery(esJSON []byte) (*Query, error) {
	var req ESRequest
	if err := json.Unmarshal(esJSON, &req); err != nil {
		return nil, err
	}
	return Parse(req.Query)
}
