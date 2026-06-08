package controllers

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
)

const brandingLogoContentType = "image/png"

var (
	brandingLogoOnce sync.Once
	brandingLogoPNG  []byte
	brandingLogoErr  error
)

func (c *Controllers) GetBrandingLogo(ctx *gin.Context) {
	brandingLogoOnce.Do(func() {
		brandingLogoPNG, brandingLogoErr = buildBrandingLogoPNG()
	})
	if brandingLogoErr != nil {
		ctx.Status(http.StatusInternalServerError)
		return
	}
	ctx.Header("Cache-Control", "public, max-age=86400")
	ctx.Data(http.StatusOK, brandingLogoContentType, brandingLogoPNG)
}

func buildBrandingLogoPNG() ([]byte, error) {
	const size = 192
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	brand := color.NRGBA{R: 0x00, G: 0x52, B: 0xd9, A: 0xff}

	drawRoundedBorder(img, brand, 16, 26, 6)
	drawCMark(img, brand, size/2, size/2, 54, 30)

	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func drawRoundedBorder(img *image.NRGBA, c color.NRGBA, radius, inset, width int) {
	bounds := img.Bounds()
	maxX := bounds.Dx() - inset - 1
	maxY := bounds.Dy() - inset - 1
	minX := inset
	minY := inset
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			outer := roundedRectDistance(x, y, minX, minY, maxX, maxY, radius) <= 0
			inner := roundedRectDistance(x, y, minX+width, minY+width, maxX-width, maxY-width, radius-width) < 0
			if outer && !inner {
				img.SetNRGBA(x, y, c)
			}
		}
	}
}

func roundedRectDistance(x, y, minX, minY, maxX, maxY, radius int) float64 {
	if radius < 0 {
		radius = 0
	}
	px := float64(x)
	py := float64(y)
	cx := clamp(px, float64(minX+radius), float64(maxX-radius))
	cy := clamp(py, float64(minY+radius), float64(maxY-radius))
	return math.Hypot(px-cx, py-cy) - float64(radius)
}

func drawCMark(img *image.NRGBA, c color.NRGBA, centerX, centerY, outerRadius, stroke int) {
	innerRadius := outerRadius - stroke
	innerSq := innerRadius * innerRadius
	outerSq := outerRadius * outerRadius
	for y := centerY - outerRadius; y <= centerY+outerRadius; y++ {
		for x := centerX - outerRadius; x <= centerX+outerRadius; x++ {
			dx := x - centerX
			dy := y - centerY
			distSq := dx*dx + dy*dy
			if distSq < innerSq || distSq > outerSq {
				continue
			}
			angle := math.Atan2(float64(dy), float64(dx))
			if angle > -0.72 && angle < 0.72 {
				continue
			}
			img.SetNRGBA(x, y, c)
		}
	}
}

func clamp(value, min, max float64) float64 {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}
