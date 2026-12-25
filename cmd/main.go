package main

import (
	"fmt"

	"github.com/JackMahfouz/KeyKeeper/store"
)

func main() {
	st := store.NewStore()

	if err := st.Push("jack", "good programmer"); err != nil {
		fmt.Println(err)
	}

	value, err := st.Pop("jack")
	fmt.Println("test 1", value, err)

	if err := st.Update("jack", "is doing well"); err != nil {
		fmt.Println(err)
	}

	value, err = st.Pop("jack")
	fmt.Println("test 2", value, err)

	if err := st.Update("jack1", "is doing well"); err != nil {
		fmt.Println(err)
	}

	value, err = st.Pop("jack")
	fmt.Println("test 3", value, err)

	value, err = st.Pop("Jack")
	fmt.Println("test 4", value, err)

	if err := st.Remove("jack"); err != nil {
		fmt.Println(err)
	}

	value, err = st.Pop("jack")
	fmt.Println("test 5", value, err)
	fmt.Println("hi i am keykeeper")
}
