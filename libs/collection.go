package libs

type Collection interface {
	Each(f func(key string, value string))
	ToJSON() ([]byte, error)
	ToArray() [][2]string
	GetKeys() []string
	Meta() map[string]int
}
