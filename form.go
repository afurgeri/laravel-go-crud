package crud

type InputType string

const (
	TextInput     InputType = "text"
	CheckboxInput InputType = "checkbox"
)

// FormField describes an editable field for the frontend.
type FormField struct {
	Name     string    `json:"name"`
	Label    string    `json:"label"`
	Type     InputType `json:"type"`
	Required bool      `json:"required,omitempty"`
}

type FormSchema struct {
	Fields []FormField `json:"fields"`
}

func (d MutationDefinition[T, Input]) FormSchema() FormSchema {
	return FormSchema{Fields: append([]FormField{}, d.Fields...)}
}
