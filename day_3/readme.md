# Day 3: Foggy Forest

## Initial idea

I treated the trees as points, connected every pair with a line, and compared the lines to find intersections. From those intersections, I checked whether four corners formed a square.

I chose a geometry-based approach with rotated squares in mind, although my first square check only handled grid-aligned ones.

## The problem

With 1,186 trees, I created 702,705 lines. Comparing every line against every other line meant roughly **247 billion checks**.

Most intersections were useless: they were not at trees, or the lines could not form square sides. I generated too much data before excluding it.

## What changed

I kept the line-and-corner approach, but stopped checking unrelated lines:

- Group lines by their tree endpoints.
- For a side with direction `(dx, dy)`, look up `(-dy, dx)`. This finds an equally long, perpendicular side, including rotated ones.
- Use those two sides to calculate the fourth corner and look up the remaining corners directly.
- Count each square only from its smallest corner, so it is counted once.
- Preallocate storage and count squares instead of storing completed rectangles.
- Split independent work across a bounded number of goroutines.

The input now produces **42,100 candidate corners** and **821 squares**.

The biggest improvement was avoiding unnecessary checks. Multithreading helped afterward, reducing the optimized runtime from about 416 ms to 348 ms in a short benchmark on my machine.

AI was used to improve the initial implementation.
