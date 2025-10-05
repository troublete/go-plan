package plan

import (
	"errors"
	"fmt"
	"sort"
)

type Element interface {
	Name() string
	DependsOn() []string
}

type simpleElement struct {
	name      string
	dependsOn []string
}

func (se *simpleElement) Name() string {
	return se.name
}

func (se *simpleElement) DependsOn() []string {
	return se.dependsOn
}

func Simple(name string, dependsOn ...string) *simpleElement {
	return &simpleElement{
		name:      name,
		dependsOn: dependsOn,
	}
}

func OrderElements(ele ...Element) ([]Element, error) {
	dependencies := map[string]map[string]bool{}
	dependents := map[string]map[string]bool{}
	// inverse the dependency order so that it is apparent which element has which dependents
	for _, e := range ele {
		var deok bool
		var de map[string]bool
		if de, deok = dependencies[e.Name()]; !deok {
			de = map[string]bool{}
		}

		for _, d := range e.DependsOn() {
			if _, ddok := de[d]; !ddok {
				de[d] = true
			}

			var v map[string]bool
			var vok bool

			// create dependent entry if not available
			if v, vok = dependents[d]; !vok {
				v = map[string]bool{}
			}

			// assign current element to it, if not set already
			if _, dok := v[e.Name()]; !dok {
				v[e.Name()] = true
			}

			dependents[d] = v
		}

		dependencies[e.Name()] = de
	}

	copyMap := func(s map[string]bool) map[string]bool {
		m := map[string]bool{}
		for k, v := range s {
			m[k] = v
		}
		return m
	}

	var isCyclic func(string, map[string]bool) bool
	isCyclic = func(start string, seen map[string]bool) bool {
		if seen == nil {
			seen = map[string]bool{}
		}

		if _, sok := seen[start]; sok {
			return true // already seen
		}

		seen[start] = true

		d, dok := dependencies[start]
		if dok {
			for sd := range d {
				// the seen branched is copied, so multiple uses of the same subtree without being
				// cyclical are allowed, which in some cases might be imperative
				if isCyclic(sd, copyMap(seen)) {
					return true
				}
			}
			return false
		}
		return false
	}

	// check element definitions
	for _, e := range ele {
		if isCyclic(e.Name(), nil) {
			return nil, errors.New(fmt.Sprintf("cyclic element detected for element '%s'", e.Name()))
		}
	}

	scoreLookup := map[string]int{}
	var score func(string, int) int
	score = func(name string, initScore int) int {
		if s, sok := scoreLookup[name]; sok {
			return s
		}

		if e, eok := dependents[name]; !eok {
			return initScore
		} else {
			for dname := range e {
				initScore += 1 + score(dname, initScore)
			}
		}

		scoreLookup[name] = initScore
		return initScore
	}

	type weighted struct {
		element Element
		weight  int
	}

	// sort based on dependents
	var sortOrder []weighted
	for _, e := range ele {
		sortOrder = append(sortOrder, weighted{
			element: e,
			weight:  score(e.Name(), 0),
		})
	}

	sort.Slice(sortOrder, func(i, j int) bool {
		return sortOrder[i].weight > sortOrder[j].weight
	})

	var o []Element
	for _, e := range sortOrder {
		o = append(o, e.element)
	}

	return o, nil
}
