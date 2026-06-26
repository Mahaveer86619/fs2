package project

import "fmt"

// TopologicalOrder returns services sorted so each service's dependencies start before it.
// Uses Kahn's algorithm. Returns an error if a dependency cycle is detected.
func TopologicalOrder(services []Service) ([]Service, error) {
	byName := make(map[string]Service, len(services))
	inDegree := make(map[string]int, len(services))
	successors := make(map[string][]string) // dep → services that list dep in DependsOn

	for _, svc := range services {
		byName[svc.Name] = svc
		if _, ok := inDegree[svc.Name]; !ok {
			inDegree[svc.Name] = 0
		}
		for _, dep := range svc.DependsOn {
			successors[dep] = append(successors[dep], svc.Name)
			inDegree[svc.Name]++
		}
	}

	// Seed the queue with services that have no dependencies.
	queue := make([]string, 0, len(services))
	for name, deg := range inDegree {
		if deg == 0 {
			queue = append(queue, name)
		}
	}

	ordered := make([]Service, 0, len(services))
	for len(queue) > 0 {
		name := queue[0]
		queue = queue[1:]
		ordered = append(ordered, byName[name])
		for _, dependent := range successors[name] {
			inDegree[dependent]--
			if inDegree[dependent] == 0 {
				queue = append(queue, dependent)
			}
		}
	}

	if len(ordered) != len(services) {
		return nil, fmt.Errorf("circular dependency detected in services")
	}

	return ordered, nil
}
