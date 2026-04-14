package spectracost

import (
	"context"
	"testing"
)

func TestWithAttribution_SetsAndReads(t *testing.T) {
	ctx := WithAttribution(context.Background(), Attribution{
		Team:    "search",
		Feature: "semantic",
	})
	got := attributionFromContext(ctx)
	if got.Team != "search" || got.Feature != "semantic" {
		t.Fatalf("attributionFromContext() = %+v", got)
	}
}

func TestWithAttribution_NestedMergesInnerWins(t *testing.T) {
	outer := WithAttribution(context.Background(), Attribution{
		Team:    "search",
		Feature: "a",
	})
	inner := WithAttribution(outer, Attribution{
		Feature:    "b",
		CustomerID: "cust_1",
	})
	got := attributionFromContext(inner)
	if got.Team != "search" {
		t.Errorf("team inherited from outer = %q, want %q", got.Team, "search")
	}
	if got.Feature != "b" {
		t.Errorf("feature = %q, want %q (inner override)", got.Feature, "b")
	}
	if got.CustomerID != "cust_1" {
		t.Errorf("customer_id = %q, want %q", got.CustomerID, "cust_1")
	}
}

func TestAttributionFromContext_NoValue(t *testing.T) {
	got := attributionFromContext(context.Background())
	if got != (Attribution{}) {
		t.Fatalf("attributionFromContext() = %+v, want zero value", got)
	}
}
