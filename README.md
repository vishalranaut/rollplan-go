# rollplan-go

Plan deployment waves under health constraints.

Preflight the service DAG before rollout. Group eligible services into deterministic waves under a surge limit. A health failure stops promotion and constructs a reverse dependency rollback sequence including the failed wave. The health callback gets a copy of the plan.

## Run the checks

Use Go 1.23 or newer with a C compiler for the race detector. From the repository root run the same checks as CI.

```sh
bash verify.sh
```

## Executable example

[Source](engine.go) · [Full test suite](engine_test.go) · [Design decision](docs/design.md)

Stop a deployment on a failed wave. Reject an invalid graph before the health callback can observe a partial rollout. The following example is the full contents of `engine_test.go`.

```go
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
```

## Limits

A planning library. It models each wave as an atomic group with a single health result. Cluster execution, deadlines and retries belong to an adapter.

## Further work

Add deployment adapters. See [contribution notes](CONTRIBUTING.md) and [license](LICENSE).
