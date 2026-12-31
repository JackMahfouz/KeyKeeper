package utils

import (
	"encoding/json"
	"maps"
	"slices"

	"github.com/JackMahfouz/KeyKeeper/libs"
)

// Collections is a set of key-value pairs that implements libs.Collection.
type Collections struct {
	data map[string]string
}

var _ libs.Collection = (*Collections)(nil)

// NewCollections copies data, so later changes to it do not affect the result.
func NewCollections(data map[string]string) *Collections {
	return &Collections{data: maps.Clone(data)}
}

// Each calls f for every pair, in key order.
func (c *Collections) Each(f func(key string, value string)) {
	for _, key := range c.GetKeys() {
		f(key, c.data[key])
	}
}

// ToJSON encodes the pairs as a JSON object.
func (c *Collections) ToJSON() ([]byte, error) {
	return json.Marshal(c.data)
}

// ToArray returns the pairs as {key, value} elements, in key order.
func (c *Collections) ToArray() [][2]string {
	pairs := make([][2]string, 0, len(c.data))
	c.Each(func(key string, value string) {
		pairs = append(pairs, [2]string{key, value})
	})
	return pairs
}

// GetKeys returns the keys in sorted order.
func (c *Collections) GetKeys() []string {
	return slices.Sorted(maps.Keys(c.data))
}

// Meta describes the collection.
func (c *Collections) Meta() map[string]int {
	return map[string]int{"count": len(c.data)}
}
