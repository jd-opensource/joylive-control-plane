package model

// TagCondition represents a condition with an operation type, type, key, and values.
type TagCondition struct {
	OpType OpType   `json:"opType"`
	Type   string   `json:"type,omitempty"`
	Key    string   `json:"key"`
	Values []string `json:"values"`
}

// OpType defines the operation types for a TagCondition.
type OpType string

const (
	OpType_EQUAL     OpType = "EQUAL"
	OpType_NOT_EQUAL OpType = "NOT_EQUAL"
	OpType_IN        OpType = "IN"
	OpType_NOT_IN    OpType = "NOT_IN"
	OpType_REGULAR   OpType = "REGULAR"
	OpType_PREFIX    OpType = "PREFIX"
)

// TagGroup represents a group of conditions with a relation type and order.
type TagGroup struct {
	RelationType RelationType   `json:"relationType"`
	Conditions   []TagCondition `json:"conditions"`
	Order        int32          `json:"order"`
}

// RelationType defines the relation types for a TagGroup.
type RelationType string

const (
	RelationType_AND RelationType = "AND"
	RelationType_OR  RelationType = "OR"
)

// TagDestination represents a destination with weight, relation type, conditions, and order.
type TagDestination struct {
	Name         string         `json:"name,omitempty"`
	Weight       int32          `json:"weight"`
	RelationType RelationType   `json:"relationType"`
	Conditions   []TagCondition `json:"conditions"`
}

// TagRule represents a rule with destinations, relation type, conditions, and order.
type TagRule struct {
	TagGroup
	Destinations []TagDestination `json:"destinations"`
}
