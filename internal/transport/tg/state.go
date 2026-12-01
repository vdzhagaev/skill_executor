package tg

type State struct {
	Skill     string
	Cmd       string
	Collected map[string]string
	NextArg   string
}
