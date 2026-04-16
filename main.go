package main

import (
	"container/list"
	"fmt"
	"os"

	"gocv.io/x/gocv"
)

const (
	UMBRAL      uint8 = 210
	AREA_UMBRAL int   = 100
)

func main() {
	imgPath := os.Args[1]
	fmt.Printf(" path %s ", imgPath)
	img := gocv.IMRead(imgPath, gocv.IMReadColor)
	if img.Empty() {
		os.Exit(1)
	}

	channels := gocv.Split(img)

	redData, err := channels[2].DataPtrUint8()
	if err != nil {
		os.Exit(1)
	}

	matriz := PixelMatrix{
		data:  redData,
		width: channels[2].Cols(),
	}

	for i := range redData {
		if redData[i] >= UMBRAL {
			redData[i] = 255
		} else {
			redData[i] = 0
		}
	}

	matriz.clearAreas(AREA_UMBRAL)
	matriz.fillAreas()
	borderImg := matriz.border()

	windowOriginal := gocv.NewWindow("Cherry Original")
	windowBorder := gocv.NewWindow("Cherry Border")

	for {
		windowOriginal.IMShow(channels[2])
		windowBorder.IMShow(borderImg)

		// Con un solo WaitKey basta para ambas
		if windowOriginal.WaitKey(1) >= 0 || windowBorder.WaitKey(1) >= 0 {
			break
		}

	}
}

type PixelMatrix struct {
	data  []uint8
	width int
}

func (p *PixelMatrix) getPixel(col int, row int) uint8 {
	return p.data[(row-1)*p.width+(col-1)]
}

func (p *PixelMatrix) setPixel(col int, row int, value uint8) {
	p.data[(row-1)*p.width+(col-1)] = value
}

func (p *PixelMatrix) clearAreas(areaUmbral int) {
	visited := make(map[[2]int]bool)
	toVisit := list.New()
	for i := 1; i < p.width+1; i++ {
		for j := 1; j < p.width+1; j++ {
			coord := [2]int{j, i}
			if p.getPixel(j, i) == 255 {
				_, exits := visited[coord]
				if !exits {
					currentArea := 0
					areaItems := list.New()
					toVisit.PushBack(coord)
					visited[coord] = true
					for toVisit.Len() > 0 {
						toVisitEl := toVisit.Front()
						visit := toVisit.Remove(toVisitEl).([2]int)
						currentArea += 1
						areaItems.PushBack(visit)
						nearbies := p.searchNearbies(visit[0], visit[1], 255)

						for dir := range nearbies {
							dirCoord, exits := nearbies[dir][true]
							if exits {
								_, exits := visited[dirCoord]
								if !exits {
									visited[dirCoord] = true
									toVisit.PushBack(dirCoord)
								}
							}
						}
					}
					if currentArea < areaUmbral {
						for areaItems.Len() > 0 {
							el := areaItems.Front()
							coord := areaItems.Remove(el).([2]int)
							p.setPixel(coord[0], coord[1], 0)
						}
					}
				}
			}
		}
	}

	coord := [2]int{1, 2}
	visited[coord] = true
	toVisit.PushBack(coord)
	element := toVisit.Front()
	if element != nil {
		toVisit.Remove(element)
	}
}

func (p *PixelMatrix) fillAreas() {
	for row := 1; row < p.width+1; row++ {
		x_left := -1
		x_right := p.width

		for col := 1; col < p.width+1; col++ {
			if p.getPixel(col, row) == 255 {
				x_left = col
				break
			}
		}
		if x_left != -1 {
			for col := 1; col < p.width+1; col++ {
				if p.getPixel(p.width-col, row) == 255 {
					x_right = p.width - col
					break
				}
			}
			for col := x_left; col <= x_right; col++ {
				p.setPixel(col, row, 255)
			}
		}
	}
}

func (p *PixelMatrix) border() gocv.Mat {
	newImg := gocv.NewMatWithSize(p.width, p.width, gocv.MatTypeCV8U)
	newImg.SetTo(gocv.Scalar{Val1: 0})

	data, err := newImg.DataPtrUint8()
	if err != nil {
		return newImg // O manejar el error
	}

	for row := 1; row < p.width+1; row++ {
		for col := 1; col < p.width+1; col++ {
			if p.getPixel(col, row) == 255 {
				nearbies := p.searchNearbies(col, row, 255)
				nCount := 0
				for dir := range nearbies {
					_, exits := nearbies[dir][true]
					if exits {
						nCount += 1
					}
				}
				if nCount < 4 {
					data[(row-1)*p.width+(col-1)] = 255
				}
			}
		}
	}
	return newImg
}

func (p *PixelMatrix) searchNearbies(col int, row int, value uint8) [8]map[bool][2]int {
	len := 0
	arr := [8]map[bool][2]int{}
	for i := -1; i < 2; i++ {
		for j := -1; j < 2; j++ {
			if i != 0 && j != 0 {
				if row+i <= p.width && row+i >= 1 && col+j <= p.width && col+j >= 1 && p.getPixel(col+j, row+i) == value {
					val := make(map[bool][2]int)
					val[true] = [2]int{col + j, row + i}
					arr[len] = val
				}
				len += 1
			}
		}
	}
	return arr
}
