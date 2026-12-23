package fieldgroup

import (
	"encoding/json"
	"fmt"
	"sort"

	_ "embed"
)

//go:embed fieldgroups.json
var builtinCatalog []byte

func builtinGroups() ([]FieldGroup, error) {
	var catalog map[string]FieldGroup
	if err := json.Unmarshal(builtinCatalog, &catalog); err != nil {
		return nil, err
	}
	groups := make([]FieldGroup, 0, len(catalog))
	for _, group := range catalog {
		group.Readonly = true
		for _, field := range group.Fields {
			if !ValidValueType(field.ValueType) {
				return nil, fmt.Errorf("builtin field group %s field %s: invalid value type %s", group.ID, field.Name, field.ValueType)
			}
		}
		groups = append(groups, group)
	}
	sort.Slice(groups, func(i, j int) bool {
		return groups[i].Name < groups[j].Name
	})
	return groups, nil
}
