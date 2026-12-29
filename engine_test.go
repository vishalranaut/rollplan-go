package engine

import "testing"
import "reflect"

func TestFailure(t *testing.T) {
	s := []Service{{"d", []string{"c"}, 1}, {"c", []string{"a", "b"}, 1}, {"b", nil, 1}, {"a", nil, 1}}
	r, e := Rollout(s, 2, func(w []string) bool { return w[0] != "c" })
	if e != nil || !reflect.DeepEqual(r.Rollback, [][]string{{"c"}, {"a", "b"}}) {
		t.Fatal(r, e)
	}
	r, e = Rollout(s, 1, func(w []string) bool { w[0] = "changed"; return true })
	if e != nil || len(r.Waves) != 4 || r.Waves[0][0] != "a" {
		t.Fatal(r, e)
	}
}
func TestNoPartialPlan(t *testing.T) {
	_, e := Rollout([]Service{{"x", nil, 1}, {"a", []string{"b"}, 1}, {"b", []string{"a"}, 1}}, 2, func([]string) bool { t.Fatal("deployed before cycle check"); return true })
	if e == nil {
		t.Fatal("cycle missed")
	}
}

func TestMissingHealthCheck(t *testing.T) {
	r, err := Rollout([]Service{{Name: "api", Surge: 1}}, 1, nil)
	if err == nil || len(r.Waves) != 0 || len(r.Rollback) != 0 {
		t.Fatal(r, err)
	}
}
