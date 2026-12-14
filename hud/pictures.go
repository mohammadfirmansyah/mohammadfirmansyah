package main

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	_ "image/png"
	"strings"

	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

const (
	maxPicture = 3 << 20   // a bigger file is not a screenshot
	maxInside  = 220 << 10 // a bigger one is made smaller before it goes into a panel
)

// photo is a screenshot, ready to be put into a panel.
type photo struct {
	w, h int
	data string // as a data address
}

// photo fetches the picture that a project has for a place on the page. It
// returns nil when there is none.
func (p project) photo(h hub, user, place, lang string) (*photo, error) {
	name := p.Pictures[place]
	if name == "" {
		return nil, nil
	}
	b, err := h.file(user, p.repo.Name, strings.ReplaceAll(name, "{lang}", lang))
	if errors.Is(err, errNotFound) {
		fmt.Printf("%s: no picture %s any more\n", p.repo.Name, name)
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	c, kind, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil || len(b) > maxPicture || c.Width < 200 || c.Height < 120 {
		fmt.Printf("%s: %s cannot be shown: %v\n", p.repo.Name, name, err)
		return nil, nil
	}
	q := &photo{w: c.Width, h: c.Height}
	if len(b) > maxInside {
		im, _, err := image.Decode(bytes.NewReader(b))
		if err != nil {
			fmt.Printf("%s: %s cannot be shown: %v\n", p.repo.Name, name, err)
			return nil, nil
		}
		small := image.NewRGBA(image.Rect(0, 0, 1240, 1240*c.Height/c.Width))
		draw.Draw(small, small.Bounds(), image.NewUniform(color.RGBA{4, 9, 13, 255}), image.Point{}, draw.Src)
		xdraw.CatmullRom.Scale(small, small.Bounds(), im, im.Bounds(), xdraw.Over, nil)
		var out bytes.Buffer
		if err := jpeg.Encode(&out, small, &jpeg.Options{Quality: 88}); err != nil {
			return nil, err
		}
		b, kind = out.Bytes(), "jpeg"
	}
	q.data = "data:image/" + kind + ";base64," + base64.StdEncoding.EncodeToString(b)
	return q, nil
}
