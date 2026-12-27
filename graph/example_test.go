package graph_test

import (
	"fmt"
	"slices"

	"github.com/jbduncan/go-containers/graph"
)

func ExampleDirected() {
	// Each edge points from a task to one that depends on it.
	tasks := graph.Directed[string]().Build()
	tasks.PutEdge("compile", "test")
	tasks.PutEdge("test", "package")
	tasks.PutEdge("test", "report")

	// Neighbors are unordered, so sort them for display.
	fmt.Println(slices.Sorted(tasks.Predecessors("test").All()))
	fmt.Println(slices.Sorted(tasks.Successors("test").All()))
	fmt.Println(tasks.HasEdgeConnecting("test", "compile"))

	// Output:
	// [compile]
	// [package report]
	// false
}

func ExampleUndirected() {
	trails := graph.Undirected[string]().Build()
	trails.PutEdge("lake", "cabin")
	trails.PutEdge("cabin", "peak")

	// A trail connects its endpoints in both directions.
	fmt.Println(trails.HasEdgeConnecting("cabin", "lake"))
	fmt.Println(trails.Degree("cabin"))
	fmt.Println(trails.HasEdgeConnecting("lake", "peak"))

	// Output:
	// true
	// 2
	// false
}

func ExampleGraph_PutEdge() {
	g := graph.Directed[int]().Build()

	// PutEdge adds the endpoints and reports whether the edge was new.
	fmt.Println(g.PutEdge(1, 2))
	fmt.Println(g.PutEdge(1, 2))
	fmt.Println(g.PutEdge(2, 1))
	fmt.Println(g.Nodes().Len(), g.Edges().Len())

	// Output:
	// true
	// false
	// true
	// 2 2
}

func ExampleBuilder_AllowsSelfLoops() {
	g := graph.Undirected[int]().AllowsSelfLoops(true).Build()
	g.PutEdge(1, 1)

	// A loop is one edge, but both ends contribute to the degree.
	fmt.Println(g.Edges().Len())
	fmt.Println(g.Degree(1))

	// Output:
	// 1
	// 2
}
