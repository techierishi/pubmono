package ui

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/draw"
	"image/png"

	"gioui.org/widget"
	"golang.org/x/exp/shiny/materialdesign/icons"
	xdraw "golang.org/x/image/draw"
)

type IconSet struct {
	Search     *widget.Icon
	Clear      *widget.Icon
	Pin        *widget.Icon
	PinOutline *widget.Icon
	Lock       *widget.Icon
	LockOpen   *widget.Icon
	Eye        *widget.Icon
	EyeOff     *widget.Icon
	Delete     *widget.Icon
	Copy       *widget.Icon
	Settings   *widget.Icon
	Pause      *widget.Icon
	Play       *widget.Icon
	Quit       *widget.Icon
	Text       *widget.Icon
	Link       *widget.Icon
	Code       *widget.Icon
	Image      *widget.Icon
}

func newIconSet() IconSet {
	must := func(b []byte) *widget.Icon {
		ic, err := widget.NewIcon(b)
		if err != nil {
			panic(err)
		}
		return ic
	}
	return IconSet{
		Search:     must(icons.ActionSearch),
		Clear:      must(icons.ContentClear),
		Pin:        must(icons.ActionBookmark),
		PinOutline: must(icons.ActionBookmarkBorder),
		Lock:       must(icons.ActionLock),
		LockOpen:   must(icons.ActionLockOpen),
		Eye:        must(icons.ActionVisibility),
		EyeOff:     must(icons.ActionVisibilityOff),
		Delete:     must(icons.ActionDelete),
		Copy:       must(icons.ContentContentCopy),
		Settings:   must(icons.ActionSettings),
		Pause:      must(icons.AVPause),
		Play:       must(icons.AVPlayArrow),
		Quit:       must(icons.ActionPowerSettingsNew),
		Text:       must(icons.EditorShortText),
		Link:       must(icons.ContentLink),
		Code:       must(icons.ActionCode),
		Image:      must(icons.EditorInsertPhoto),
	}
}

// resizePNG scales a PNG image to size x size.
func resizePNG(pngBytes []byte, size int) []byte {
	src, err := png.Decode(bytes.NewReader(pngBytes))
	if err != nil {
		return pngBytes
	}
	dst := image.NewNRGBA(image.Rect(0, 0, size, size))
	draw.Draw(dst, dst.Bounds(), image.Transparent, image.Point{}, draw.Src)
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Over, nil)

	var out bytes.Buffer
	if err := png.Encode(&out, dst); err != nil {
		return pngBytes
	}
	return out.Bytes()
}

// pngToTrayICO resizes a PNG to 32x32 and wraps it in a single-entry Windows ICO container.
func pngToTrayICO(pngBytes []byte) []byte {
	payload := resizePNG(pngBytes, 32)
	if len(payload) == 0 {
		return pngBytes
	}
	const size = 32

	// ICONDIR (6 bytes) + ICONDIRENTRY (16 bytes) + PNG payload.
	var ico bytes.Buffer
	_ = binary.Write(&ico, binary.LittleEndian, uint16(0)) // reserved
	_ = binary.Write(&ico, binary.LittleEndian, uint16(1)) // type: 1 = icon
	_ = binary.Write(&ico, binary.LittleEndian, uint16(1)) // image count

	ico.WriteByte(size) // width
	ico.WriteByte(size) // height
	ico.WriteByte(0)    // color count
	ico.WriteByte(0)    // reserved
	_ = binary.Write(&ico, binary.LittleEndian, uint16(1))            // color planes
	_ = binary.Write(&ico, binary.LittleEndian, uint16(32))           // bits per pixel
	_ = binary.Write(&ico, binary.LittleEndian, uint32(len(payload))) // bytes in res
	_ = binary.Write(&ico, binary.LittleEndian, uint32(22))           // offset
	ico.Write(payload)
	return ico.Bytes()
}
