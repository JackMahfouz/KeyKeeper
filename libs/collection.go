package libs

type collection interface {
	Each(f *func())
	ToJSON()
	ToArray()
	GetKeys()
	Meta()
}

