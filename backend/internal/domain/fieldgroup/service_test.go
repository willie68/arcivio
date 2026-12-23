package fieldgroup

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/willie68/arcivio/internal/domain/models"
)

func TestValueTypesAndEmptyList(t *testing.T) {
	assert.Equal(t, []string{"bool", "int", "decimal", "double", "text", "multiline", "datetime", "intref", "file"}, ValueTypes())
	for _, valueType := range ValueTypes() {
		assert.True(t, ValidValueType(valueType))
	}

	svc := New(&memStore{groups: map[string]FieldGroup{}, listNil: true})
	listed, err := svc.List(context.Background())
	require.NoError(t, err)
	assert.Empty(t, listed)
	_, err = svc.Get(context.Background(), " ")
	assert.ErrorIs(t, err, ErrNotFound)
	assert.ErrorIs(t, svc.Delete(context.Background(), "missing"), ErrNotFound)
}

func TestCreateRejectsDuplicateFieldNames(t *testing.T) {
	svc := New(newMemStore())
	_, err := svc.Create(context.Background(), Input{
		Name: "beleg",
		Fields: []Field{
			{Name: "Amount", ValueType: models.ValueTypeDecimal},
			{Name: "amount", ValueType: models.ValueTypeText},
		},
	})
	assert.ErrorIs(t, err, ErrInvalid)
}

func TestCreateAndRename(t *testing.T) {
	svc := New(newMemStore())
	svc.ids = func() string { return "fg1" }
	created, err := svc.Create(context.Background(), Input{
		Name:   " beleg ",
		Labels: models.LabelText{De: " Beleg ", En: "Voucher"},
		Fields: []Field{{
			Name:        "number",
			Labels:      models.LabelText{De: "Nummer", En: "Number"},
			Description: models.LabelText{De: "Belegnummer", En: "Voucher number"},
			ValueType:   models.ValueTypeText,
			Mandatory:   true,
		}},
	})
	require.NoError(t, err)
	assert.Equal(t, "fg1", created.ID)
	assert.Equal(t, "beleg", created.Name)
	assert.Equal(t, "Beleg", created.Labels.De)
	assert.Equal(t, models.ValueTypeText, created.Fields[0].ValueType)
	assert.True(t, created.Fields[0].Mandatory)

	_, err = svc.Create(context.Background(), Input{Name: "BELEG"})
	assert.ErrorIs(t, err, ErrAlreadyExists)

	updated, err := svc.Update(context.Background(), created.ID, Input{
		Name:   "parties",
		Fields: []Field{{Name: "when", ValueType: models.ValueTypeDateTime}},
	})
	require.NoError(t, err)
	assert.Equal(t, "parties", updated.Name)
	require.Len(t, updated.Fields, 1)
	assert.Equal(t, models.ValueTypeDateTime, updated.Fields[0].ValueType)
}

func TestUpdateKeepsOwnName(t *testing.T) {
	svc := New(newMemStore())
	created, err := svc.Create(context.Background(), Input{Name: "beleg"})
	require.NoError(t, err)
	updated, err := svc.Update(context.Background(), created.ID, Input{
		Name: "beleg",
		Fields: []Field{
			{Name: "flag", ValueType: models.ValueTypeBool},
			{Name: "count", ValueType: models.ValueTypeInt},
			{Name: "rate", ValueType: models.ValueTypeDouble},
			{Name: "note", ValueType: models.ValueTypeMultiline},
		},
	})
	require.NoError(t, err)
	assert.Equal(t, created.ID, updated.ID)
	assert.Len(t, updated.Fields, 4)
}

func TestCreateAcceptsIntrefAndFile(t *testing.T) {
	svc := New(newMemStore())
	created, err := svc.Create(context.Background(), Input{
		Name: "refs",
		Fields: []Field{
			{Name: "owner", ValueType: models.ValueTypeIntRef},
			{Name: "attachment", ValueType: models.ValueTypeFile},
		},
	})
	require.NoError(t, err)
	require.Len(t, created.Fields, 2)
	assert.Equal(t, models.ValueTypeIntRef, created.Fields[0].ValueType)
	assert.Equal(t, models.ValueTypeFile, created.Fields[1].ValueType)
}

func TestRejectsUnknownValueTypeAndBadName(t *testing.T) {
	svc := New(newMemStore())
	_, err := svc.Create(context.Background(), Input{
		Name:   "beleg",
		Fields: []Field{{Name: "amount", ValueType: "nonesuch"}},
	})
	assert.ErrorIs(t, err, ErrInvalid)

	_, err = svc.Create(context.Background(), Input{Name: "1beleg"})
	assert.ErrorIs(t, err, ErrInvalid)

	_, err = svc.Create(context.Background(), Input{Name: strings.Repeat("a", maxNameLen+1)})
	assert.ErrorIs(t, err, ErrInvalid)
}

func TestDeleteRejectedWhenUsed(t *testing.T) {
	svc := New(newMemStore())
	created, err := svc.Create(context.Background(), Input{Name: "beleg"})
	require.NoError(t, err)
	svc.BindUsage(usageFunc(func(string) (bool, error) { return true, nil }))
	assert.ErrorIs(t, svc.Delete(context.Background(), created.ID), ErrInUse)
	got, err := svc.Get(context.Background(), created.ID)
	require.NoError(t, err)
	assert.Equal(t, created.ID, got.ID)
}

type usageFunc func(groupID string) (bool, error)

func (f usageFunc) UsesGroup(_ context.Context, groupID string) (bool, error) {
	return f(groupID)
}

func TestDeleteUsageError(t *testing.T) {
	svc := New(newMemStore())
	created, err := svc.Create(context.Background(), Input{Name: "beleg"})
	require.NoError(t, err)
	svc.BindUsage(usageFunc(func(string) (bool, error) {
		return false, errors.New("usage down")
	}))
	assert.EqualError(t, svc.Delete(context.Background(), created.ID), "usage down")
}

func TestEnsureBuiltinImportsMissingGroups(t *testing.T) {
	st := newMemStore()
	svc := New(st)
	require.NoError(t, svc.EnsureBuiltin(context.Background()))
	system, err := st.GetByID(context.Background(), "system")
	require.NoError(t, err)
	assert.True(t, system.Readonly)
	assert.Equal(t, "system", system.Name)
	require.NotEmpty(t, system.Fields)
	var creator Field
	for _, field := range system.Fields {
		if field.Name == "creator" {
			creator = field
		}
	}
	assert.Equal(t, models.ValueTypeIntRef, creator.ValueType)
	for _, field := range system.Fields {
		assert.True(t, ValidValueType(field.ValueType), field.Name)
	}

	before, err := st.List(context.Background())
	require.NoError(t, err)
	require.NoError(t, svc.EnsureBuiltin(context.Background()))
	after, err := st.List(context.Background())
	require.NoError(t, err)
	assert.Len(t, after, len(before))
}

func TestEnsureBuiltinRefreshesShippedValueTypes(t *testing.T) {
	st := newMemStore()
	require.NoError(t, st.Create(context.Background(), FieldGroup{
		ID:       SystemGroupID,
		Name:     "system",
		Readonly: true,
		Fields: []Field{
			{Name: "ID", ValueType: "string", Mandatory: true},
			{Name: "createdAt", ValueType: "date", Mandatory: true},
			{Name: "creator", ValueType: "intref:user", Mandatory: true},
		},
	}))
	svc := New(st)
	require.NoError(t, svc.EnsureBuiltin(context.Background()))

	system, err := st.GetByID(context.Background(), SystemGroupID)
	require.NoError(t, err)
	require.NotEmpty(t, system.Fields)
	byName := map[string]string{}
	for _, field := range system.Fields {
		byName[field.Name] = field.ValueType
		assert.True(t, ValidValueType(field.ValueType), field.Name)
	}
	assert.Equal(t, models.ValueTypeText, byName["ID"])
	assert.Equal(t, models.ValueTypeDateTime, byName["createdAt"])
	assert.Equal(t, models.ValueTypeIntRef, byName["creator"])
}

func TestReadonlyGroupRejectsChange(t *testing.T) {
	st := newMemStore()
	require.NoError(t, st.Create(context.Background(), FieldGroup{ID: "system", Name: "system", Readonly: true}))
	svc := New(st)
	_, err := svc.Update(context.Background(), "system", Input{Name: "other"})
	assert.ErrorIs(t, err, ErrReadonly)
	assert.ErrorIs(t, svc.Delete(context.Background(), "system"), ErrReadonly)
	stored, err := st.GetByID(context.Background(), "system")
	require.NoError(t, err)
	assert.Equal(t, "system", stored.Name)
}
func TestDelete(t *testing.T) {
	svc := New(newMemStore())
	created, err := svc.Create(context.Background(), Input{Name: "beleg"})
	require.NoError(t, err)
	require.NoError(t, svc.Delete(context.Background(), created.ID))
	_, err = svc.Get(context.Background(), created.ID)
	assert.ErrorIs(t, err, ErrNotFound)
	assert.ErrorIs(t, svc.Delete(context.Background(), created.ID), ErrNotFound)
}

type memStore struct {
	groups  map[string]FieldGroup
	listNil bool
}

func newMemStore() *memStore {
	return &memStore{groups: map[string]FieldGroup{}}
}

func (m *memStore) List(context.Context) ([]FieldGroup, error) {
	if m.listNil {
		m.listNil = false
		return nil, nil
	}
	out := make([]FieldGroup, 0, len(m.groups))
	for _, group := range m.groups {
		out = append(out, group)
	}
	return out, nil
}

func (m *memStore) GetByID(_ context.Context, id string) (*FieldGroup, error) {
	group, ok := m.groups[id]
	if !ok {
		return nil, ErrNotFound
	}
	return &group, nil
}

func (m *memStore) GetByName(_ context.Context, name string) (*FieldGroup, error) {
	for _, group := range m.groups {
		if strings.EqualFold(group.Name, name) {
			cp := group
			return &cp, nil
		}
	}
	return nil, ErrNotFound
}

func (m *memStore) Create(_ context.Context, group FieldGroup) error {
	if _, err := m.GetByName(context.Background(), group.Name); err == nil {
		return ErrAlreadyExists
	}
	m.groups[group.ID] = group
	return nil
}

func (m *memStore) Update(_ context.Context, group FieldGroup) error {
	if _, ok := m.groups[group.ID]; !ok {
		return ErrNotFound
	}
	m.groups[group.ID] = group
	return nil
}

func (m *memStore) Delete(_ context.Context, id string) error {
	if _, ok := m.groups[id]; !ok {
		return ErrNotFound
	}
	delete(m.groups, id)
	return nil
}
