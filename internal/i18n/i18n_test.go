package i18n

import "testing"

func TestDictionaryKeyParity(t *testing.T) {
	for k, v := range zhDict {
		if v == "" {
			t.Errorf("zhDict[%q] is empty", k)
		}
		if _, ok := enDict[k]; !ok {
			t.Errorf("key %q missing in enDict", k)
		}
	}
	for k, v := range enDict {
		if v == "" {
			t.Errorf("enDict[%q] is empty", k)
		}
		if _, ok := zhDict[k]; !ok {
			t.Errorf("key %q missing in zhDict", k)
		}
	}
}
