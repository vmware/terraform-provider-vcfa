// © Broadcom. All Rights Reserved.
// The term "Broadcom" refers to Broadcom Inc. and/or its subsidiaries.
// SPDX-License-Identifier: MPL-2.0

package fakevcfa

import (
	"fmt"
	"io"
	"sort"
	"sync"
)

// Evidence is how well a behaviour of the Fake VCFA is known to match VCF Automation.
type Evidence string

const (
	// Documented behaviours are described in public Broadcom documentation.
	Documented Evidence = "documented"
	// Reported behaviours are read from public source code, such as vm-operator or upstream's client.
	Reported Evidence = "reported"
	// Proposed behaviours are assumptions. Each one has a pending check in the Planning repo's
	// evidence/lab-checks.md, named in its Source.
	Proposed Evidence = "proposed"
	// Scenario behaviours only make the fake fail, so they claim nothing about VCF Automation.
	Scenario Evidence = "scenario"
)

// Behaviour is one entry of the behaviour registry: something the Fake VCFA does beyond plain CRUD.
type Behaviour struct {
	// ID is a short, stable name, such as "vm.default-eth0".
	ID string
	// Description is one sentence saying what the fake does.
	Description string
	// Evidence is the evidence level of the behaviour.
	Evidence Evidence
	// Source links the public source, or names the lab check for a proposed behaviour.
	Source string
	// OptIn is true when a test has to enable the behaviour through a hook; otherwise it is always on.
	OptIn bool
}

// registry holds every behaviour the Fake VCFA may implement. A behaviour with no entry here may
// not be implemented: Server.use panics on an unknown ID.
var registry = map[string]Behaviour{}

func register(b Behaviour) {
	if _, ok := registry[b.ID]; ok {
		panic(fmt.Sprintf("fakevcfa: behaviour %q registered twice", b.ID))
	}
	registry[b.ID] = b
}

// Behaviours returns every registered behaviour, sorted by ID.
func Behaviours() []Behaviour {
	out := make([]Behaviour, 0, len(registry))
	for _, b := range registry {
		out = append(out, b)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// Lookup returns the behaviour registered under id.
func Lookup(id string) (Behaviour, bool) {
	b, ok := registry[id]
	return b, ok
}

// relied records the behaviours that fired during this test binary's run, across every Server.
var relied = struct {
	sync.Mutex
	ids map[string]bool
}{ids: map[string]bool{}}

func markRelied(id string) {
	relied.Lock()
	relied.ids[id] = true
	relied.Unlock()
}

// ReliedOn returns the IDs of the behaviours with the given evidence that fired so far in this
// test binary, sorted.
func ReliedOn(evidence Evidence) []string {
	relied.Lock()
	defer relied.Unlock()
	var out []string
	for id := range relied.ids {
		if registry[id].Evidence == evidence {
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return out
}

// ReportProposed writes the proposed behaviours this test binary relied on, one per line with
// its lab check. Fake-backed test packages call it from TestMain, so every run ends with the list.
func ReportProposed(w io.Writer) {
	ids := ReliedOn(Proposed)
	if len(ids) == 0 {
		_, _ = fmt.Fprintln(w, "fakevcfa: relied on no proposed behaviours")
		return
	}
	_, _ = fmt.Fprintln(w, "fakevcfa: relied on these proposed behaviours (unconfirmed against VCF Automation):")
	for _, id := range ids {
		b := registry[id]
		_, _ = fmt.Fprintf(w, "  %s: %s (%s)\n", b.ID, b.Description, b.Source)
	}
}
