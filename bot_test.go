package main

import (
	"os"
	"reflect"
	"testing"
)

func TestFactsToStr(t *testing.T) {
	user := &UserData{
		Facts: map[string]string{
			"age":      "25",
			"color":    "blue",
			"siblings": "2",
		},
	}

	got := FactsToStr(user)
	wantSubstrs := []string{"age - 25", "color - blue", "siblings - 2"}

	for _, s := range wantSubstrs {
		if !contains(got, s) {
			t.Errorf("FactsToStr() = %v, want it to contain %v", got, s)
		}
	}
}

// простой хелпер
func contains(str, substr string) bool {
	return len(str) >= len(substr) && (str == substr || len(str) > len(substr) && (str[0:len(substr)] == substr || contains(str[1:], substr)))
}

func TestPersistence_SaveLoad(t *testing.T) {
	file := "testdata.json"
	defer os.Remove(file)

	p := &Persistence{
		Users: map[int64]*UserData{
			123: {
				Facts: map[string]string{"age": "30"},
			},
		},
	}

	err := SaveData(file, p)
	if err != nil {
		t.Fatalf("SaveData failed: %v", err)
	}

	loaded, err := LoadData(file)
	if err != nil {
		t.Fatalf("LoadData failed: %v", err)
	}

	if !reflect.DeepEqual(p, loaded) {
		t.Errorf("Loaded data %+v does not match saved %+v", loaded, p)
	}
}

func TestKeys(t *testing.T) {
	m := map[string]string{"a": "1", "b": "2"}
	k := keys(m)
	expected := []string{"a", "b"}

	for _, e := range expected {
		found := false
		for _, v := range k {
			if v == e {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("key %s not found in keys function output", e)
		}
	}
}
