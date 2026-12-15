# Delivery

## Goal

Plan deployment waves under health constraints.

## Decision

Preflight the service DAG before rollout. Group eligible services into deterministic waves under a surge limit. A health failure stops promotion and constructs a reverse dependency rollback sequence including the failed wave. The health callback gets a copy of the plan.

## Constraints

A planning library. It models each wave as an atomic group with a single health result. Cluster execution, deadlines and retries belong to an adapter.

## Verification

Stop a deployment on a failed wave. Reject an invalid graph before the health callback can observe a partial rollout. Run [the checks](../engine_test.go) with `bash verify.sh`. The optional `bash benchmark.sh` measures the full verification cycle, including tool startup and compilation where applicable.
