package skillkit

type Response interface {
	isResponse()
	Actions() []Action
	Notice() string
}

type Action struct {
	Label       string
	CommandCall CommandCall
}

type CommandCall struct {
	SkillName   string
	CommandName string
	Arguments   map[string]string
	Collect     []string
}

type TextResponse struct {
	Text       string
	ActionList []Action
	NoticeText string
}

func (TextResponse) isResponse() {}
func (r TextResponse) Actions() []Action {
	return r.ActionList
}
func (r TextResponse) Notice() string {
	return r.NoticeText
}

type Item struct {
	ID         string
	Label      string
	ActionList []Action
}

func (i Item) Actions() []Action {
	return i.ActionList
}

type ItemsResponse struct {
	Items      []Item
	ActionList []Action
	NoticeText string
}

func (ItemsResponse) isResponse() {}
func (r ItemsResponse) Actions() []Action {
	return r.ActionList
}
func (r ItemsResponse) Notice() string {
	return r.NoticeText
}

type Field struct {
	Label string
	Value string
}

type DetailResponse struct {
	Fields     []Field
	ActionList []Action
	NoticeText string
}

func (DetailResponse) isResponse() {}
func (r DetailResponse) Actions() []Action {
	return r.ActionList
}
func (r DetailResponse) Notice() string {
	return r.NoticeText
}
