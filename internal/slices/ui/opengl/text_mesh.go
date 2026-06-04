package opengl

import "math"

type Vec2 struct {
	X float32
	Y float32
}

type Vec3 struct {
	X float32
	Y float32
	Z float32
}

type Triangle struct {
	A Vec3
	B Vec3
	C Vec3
}

type Mesh struct {
	Triangles []Triangle
}

func (m Mesh) Draw() {
	Begin(TRIANGLES)
	for _, tri := range m.Triangles {
		Vertex3f(tri.A.X, tri.A.Y, tri.A.Z)
		Vertex3f(tri.B.X, tri.B.Y, tri.B.Z)
		Vertex3f(tri.C.X, tri.C.Y, tri.C.Z)
	}
	End()
}

type Quad [4]Vec2

func BuildTextMesh(text string) Mesh {
	const (
		letterWidth  = 1.0
		letterHeight = 1.6
		stroke       = 0.2
		advance      = 1.2
		depth        = 0.3
	)

	var tris []Triangle
	offsetX := float32(0)
	for _, ch := range text {
		for _, quad := range letterQuads(ch, letterWidth, letterHeight, stroke) {
			addQuadExtrude(&tris, offsetQuad(quad, offsetX, 0), depth)
		}
		offsetX += advance
	}

	mesh := Mesh{Triangles: tris}
	mesh.center()
	return mesh
}

func (m *Mesh) center() {
	if len(m.Triangles) == 0 {
		return
	}
	minX, maxX := m.Triangles[0].A.X, m.Triangles[0].A.X
	minY, maxY := m.Triangles[0].A.Y, m.Triangles[0].A.Y
	minZ, maxZ := m.Triangles[0].A.Z, m.Triangles[0].A.Z

	for _, tri := range m.Triangles {
		for _, v := range []Vec3{tri.A, tri.B, tri.C} {
			if v.X < minX {
				minX = v.X
			}
			if v.X > maxX {
				maxX = v.X
			}
			if v.Y < minY {
				minY = v.Y
			}
			if v.Y > maxY {
				maxY = v.Y
			}
			if v.Z < minZ {
				minZ = v.Z
			}
			if v.Z > maxZ {
				maxZ = v.Z
			}
		}
	}

	cx := (minX + maxX) / 2
	cy := (minY + maxY) / 2
	cz := (minZ + maxZ) / 2

	for i := range m.Triangles {
		m.Triangles[i].A.X -= cx
		m.Triangles[i].A.Y -= cy
		m.Triangles[i].A.Z -= cz
		m.Triangles[i].B.X -= cx
		m.Triangles[i].B.Y -= cy
		m.Triangles[i].B.Z -= cz
		m.Triangles[i].C.X -= cx
		m.Triangles[i].C.Y -= cy
		m.Triangles[i].C.Z -= cz
	}
}

func letterQuads(ch rune, w, h, stroke float32) []Quad {
	switch ch {
	case 'H':
		return []Quad{
			rect(0, 0, stroke, h),
			rect(w-stroke, 0, stroke, h),
			rect(stroke, h/2-stroke/2, w-2*stroke, stroke),
		}
	case 'L':
		return []Quad{
			rect(0, 0, stroke, h),
			rect(stroke, 0, w-stroke, stroke),
		}
	case 'U':
		return []Quad{
			rect(0, stroke, stroke, h-stroke),
			rect(w-stroke, stroke, stroke, h-stroke),
			rect(0, 0, w, stroke),
		}
	case 'S':
		return []Quad{
			rect(0, h-stroke, w, stroke),
			rect(0, h/2-stroke/2, w, stroke),
			rect(0, 0, w, stroke),
			rect(0, h/2, stroke, h/2-stroke/2),
			rect(w-stroke, stroke, stroke, h/2-stroke/2),
		}
	case 'O':
		return []Quad{
			rect(0, h-stroke, w, stroke),
			rect(0, 0, w, stroke),
			rect(0, stroke, stroke, h-2*stroke),
			rect(w-stroke, stroke, stroke, h-2*stroke),
		}
	case 'V':
		left := strokeQuad(Vec2{X: 0, Y: h}, Vec2{X: w / 2, Y: 0}, stroke)
		right := strokeQuad(Vec2{X: w, Y: h}, Vec2{X: w / 2, Y: 0}, stroke)
		return []Quad{left, right}
	default:
		return nil
	}
}

func rect(x, y, w, h float32) Quad {
	return Quad{
		{X: x, Y: y},
		{X: x + w, Y: y},
		{X: x + w, Y: y + h},
		{X: x, Y: y + h},
	}
}

func strokeQuad(a, b Vec2, thickness float32) Quad {
	dx := float64(b.X - a.X)
	dy := float64(b.Y - a.Y)
	length := math.Hypot(dx, dy)
	if length == 0 {
		return rect(a.X, a.Y, thickness, thickness)
	}
	nx := -dy / length
	ny := dx / length
	ox := float32(nx) * (thickness / 2)
	oy := float32(ny) * (thickness / 2)
	return Quad{
		{X: a.X + ox, Y: a.Y + oy},
		{X: a.X - ox, Y: a.Y - oy},
		{X: b.X - ox, Y: b.Y - oy},
		{X: b.X + ox, Y: b.Y + oy},
	}
}

func offsetQuad(q Quad, dx, dy float32) Quad {
	return Quad{
		{X: q[0].X + dx, Y: q[0].Y + dy},
		{X: q[1].X + dx, Y: q[1].Y + dy},
		{X: q[2].X + dx, Y: q[2].Y + dy},
		{X: q[3].X + dx, Y: q[3].Y + dy},
	}
}

func addQuadExtrude(tris *[]Triangle, quad Quad, depth float32) {
	front := [4]Vec3{
		{X: quad[0].X, Y: quad[0].Y, Z: 0},
		{X: quad[1].X, Y: quad[1].Y, Z: 0},
		{X: quad[2].X, Y: quad[2].Y, Z: 0},
		{X: quad[3].X, Y: quad[3].Y, Z: 0},
	}
	back := [4]Vec3{
		{X: quad[0].X, Y: quad[0].Y, Z: -depth},
		{X: quad[1].X, Y: quad[1].Y, Z: -depth},
		{X: quad[2].X, Y: quad[2].Y, Z: -depth},
		{X: quad[3].X, Y: quad[3].Y, Z: -depth},
	}

	addQuad(tris, front[0], front[1], front[2], front[3])
	addQuad(tris, back[3], back[2], back[1], back[0])

	for i := 0; i < 4; i++ {
		next := (i + 1) % 4
		addQuad(tris, front[i], front[next], back[next], back[i])
	}
}

func addQuad(tris *[]Triangle, a, b, c, d Vec3) {
	*tris = append(*tris,
		Triangle{A: a, B: b, C: c},
		Triangle{A: a, B: c, C: d},
	)
}
