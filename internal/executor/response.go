package executor

type Response interface {
	isResponse()
}

type TextResponse struct {
	Text string
}

func (TextResponse) isResponse() {}

type Item struct {
	ID    string
	Label string
}

type ItemsResponse struct {
	Items []Item
}

func (ItemsResponse) isResponse() {}

type Field struct {
	Label string
	Value string
}

type DetailResponse struct {
	Fields []Field
}

func (DetailResponse) isResponse() {}
