// Path and axis arithmetic for the hourly chart.

export type Point = [number, number]

// smoothPath draws a monotone cubic curve through points, so the line never overshoots an hour's
// value between two readings (Fritsch and Carlson's method).
export function smoothPath(points: Point[]): string {
  const n = points.length
  const first = points[0]
  if (!first) return ''
  if (n === 1) return `M${first[0]},${first[1]}`
  const xs = points.map((p) => p[0])
  const ys = points.map((p) => p[1])
  const slopes: number[] = []
  for (let i = 0; i < n - 1; i++) {
    slopes.push((ys[i + 1]! - ys[i]!) / (xs[i + 1]! - xs[i]!))
  }
  const tangents: number[] = [slopes[0]!]
  for (let i = 1; i < n - 1; i++) {
    const before = slopes[i - 1]!
    const after = slopes[i]!
    tangents.push(before * after <= 0 ? 0 : (before + after) / 2)
  }
  tangents.push(slopes[n - 2]!)
  for (let i = 0; i < n - 1; i++) {
    const slope = slopes[i]!
    if (slope === 0) {
      tangents[i] = 0
      tangents[i + 1] = 0
      continue
    }
    const a = tangents[i]! / slope
    const b = tangents[i + 1]! / slope
    const length = a * a + b * b
    if (length > 9) {
      const scale = 3 / Math.sqrt(length)
      tangents[i] = scale * a * slope
      tangents[i + 1] = scale * b * slope
    }
  }
  let path = `M${xs[0]},${ys[0]}`
  for (let i = 0; i < n - 1; i++) {
    const dx = (xs[i + 1]! - xs[i]!) / 3
    path +=
      ` C${xs[i]! + dx},${ys[i]! + tangents[i]! * dx}` +
      ` ${xs[i + 1]! - dx},${ys[i + 1]! - tangents[i + 1]! * dx}` +
      ` ${xs[i + 1]},${ys[i + 1]}`
  }
  return path
}

// ticks returns round values from low to high, about count of them.
export function ticks(low: number, high: number, count: number): number[] {
  const rough = (high - low) / count
  const step = [1, 2, 5, 10, 20, 25, 50].find((s) => s >= rough) ?? 100
  const values: number[] = []
  for (let v = Math.ceil(low / step) * step; v <= high; v += step) {
    values.push(v)
  }
  return values
}
