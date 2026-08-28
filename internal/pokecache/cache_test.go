package pokecache

import (
	"fmt"
	"testing"
	"time"
)

func TestAddGet(t *testing.T) {
	const interval = 5 * time.Second
	cases := []struct {
		key string
		val []byte
	}{
		{
			key: "https://example.com",
			val: []byte("testdata"),
		},
		{
			key: "https://example.com/path",
			val: []byte("moretestdata"),
		},
	}

	for i, c := range cases {
		t.Run(fmt.Sprintf("Testcase %v", i), func(t *testing.T) {
			cache := NewCache(interval)
			cache.Add(c.key, c.val)
			valList, ok := cache.Get(c.key)
			if !ok {
				t.Errorf("doesn't find key")
				return
			}
			if string(valList) != string(c.val) {
				t.Errorf("the value is different")
				return
			}
		})
	}

}

func TestReaploop(t *testing.T) {
	timeInterval := 5 * time.Millisecond
	timeWaiting := timeInterval + 2*time.Microsecond
	cache := NewCache(timeInterval)
	cache.Add("newresponse", []byte("helloworld"))
	if _, ok := cache.Get("newresponse"); !ok {
		t.Errorf("expected to find the key")
		return
	}
	time.Sleep(timeWaiting)
	if _, ok := cache.Get("newresponse"); ok {
		t.Errorf("expected to not find the key")
		return
	}
}
