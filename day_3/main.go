package main

import (
	"os"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
)

type Point struct {
	X int
	Y int
}
type Line struct {
	Start Point
	End   Point
}
type Intersection struct {
	Point Point
	Lines [2]Line
}

func main() {
	parsedFile, err := readInput("files/input.txt")
	if err != nil {
		panic(err)
	}
	treePoints := extractTreePoints(parsedFile)

	arrayOfLines := createLines(treePoints)
	candidateCorners := findCandidateCorners(arrayOfLines)
	answer := findRealRectangles(candidateCorners)
	println(answer)
}

func findRealRectangles(candidateIntersections []Intersection) int {
	corners := make(map[[3]Point]struct{}, len(candidateIntersections))
	for _, intersection := range candidateIntersections {
		a := otherEndpoint(intersection.Lines[0], intersection.Point)
		b := otherEndpoint(intersection.Lines[1], intersection.Point)
		corners[cornerKey(intersection.Point, a, b)] = struct{}{}
	}

	var count atomic.Int64
	parallelFor(len(candidateIntersections), func(start, end int) {
		localCount := 0
		for _, corner := range candidateIntersections[start:end] {
			point := corner.Point
			a := otherEndpoint(corner.Lines[0], point)
			b := otherEndpoint(corner.Lines[1], point)
			opposite := Point{X: a.X + b.X - point.X, Y: a.Y + b.Y - point.Y}

			// Only the smallest corner counts a square, regardless of rotation.
			if !pointLess(point, a) || !pointLess(point, b) || !pointLess(point, opposite) {
				continue
			}
			if _, ok := corners[cornerKey(a, point, opposite)]; !ok {
				continue
			}
			if _, ok := corners[cornerKey(b, point, opposite)]; !ok {
				continue
			}
			if _, ok := corners[cornerKey(opposite, a, b)]; !ok {
				continue
			}
			localCount++
		}
		count.Add(int64(localCount))
	})
	return int(count.Load())
}

func cornerKey(point, a, b Point) [3]Point {
	if pointLess(b, a) {
		a, b = b, a
	}
	return [3]Point{point, a, b}
}

func pointLess(a, b Point) bool {
	return a.X < b.X || (a.X == b.X && a.Y < b.Y)
}

func otherEndpoint(line Line, point Point) Point {
	if line.Start == point {
		return line.End
	}
	return line.Start
}

func createLines(points []Point) []Line {
	n := len(points)
	lines := make([]Line, n*(n-1)/2)
	parallelFor(n, func(start, end int) {
		for i := start; i < end; i++ {
			offset := i * (2*n - i - 1) / 2
			for j := i + 1; j < n; j++ {
				lines[offset+j-i-1] = Line{Start: points[i], End: points[j]}
			}
		}
	})
	return lines
}

func extractTreePoints(parsedFile []string) []Point {
	points := []Point{}
	for y, line := range parsedFile {
		for x, char := range line {
			if char == '#' {
				points = append(points, Point{X: x, Y: y})
			}
		}
	}
	return points
}

// readInput return string
func readInput(s string) ([]string, error) {
	data, err := os.ReadFile(s)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(string(data), "\n")
	return lines, nil
}
func parallelFor(total int, process func(start, end int)) {
	workers := min(runtime.GOMAXPROCS(0), total)
	if workers == 0 {
		return
	}
	if workers == 1 {
		process(0, total)
		return
	}
	var workersDone sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		start, end := worker*total/workers, (worker+1)*total/workers
		workersDone.Go(func() {
			process(start, end)
		})
	}
	workersDone.Wait()
}

func findCandidateCorners(lines []Line) []Intersection {
	degrees := make(map[Point]int)
	for _, line := range lines {
		if line.Start != line.End {
			degrees[line.Start]++
			degrees[line.End]++
		}
	}
	linesByPoint := make(map[Point][]int, len(degrees))
	points := make([]Point, 0, len(degrees))
	for point, degree := range degrees {
		points = append(points, point)
		linesByPoint[point] = make([]int, 0, degree)
	}
	for i, line := range lines {
		if line.Start == line.End {
			continue
		}
		linesByPoint[line.Start] = append(linesByPoint[line.Start], i)
		linesByPoint[line.End] = append(linesByPoint[line.End], i)
	}

	cornersByPoint := make([][]Intersection, len(points))
	parallelFor(len(points), func(start, end int) {
		for p := start; p < end; p++ {
			point := points[p]
			incident := linesByPoint[point]
			directions := make(map[Point]int, len(incident))
			for _, i := range incident {
				other := otherEndpoint(lines[i], point)
				directions[Point{X: other.X - point.X, Y: other.Y - point.Y}] = i
			}
			for direction, i := range directions {
				// A 90-degree rotation preserves length and finds each side pair once.
				perpendicular := Point{X: -direction.Y, Y: direction.X}
				if j, ok := directions[perpendicular]; ok {
					cornersByPoint[p] = append(cornersByPoint[p], Intersection{
						Point: point,
						Lines: [2]Line{lines[i], lines[j]},
					})
				}
			}
		}
	})
	total := 0
	for _, corners := range cornersByPoint {
		total += len(corners)
	}
	corners := make([]Intersection, 0, total)
	for _, group := range cornersByPoint {
		corners = append(corners, group...)
	}
	return corners
}
