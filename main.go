package main

import (
	"fmt"
	"image"
	"image/color"
	"log"

	"gocv.io/x/gocv"
)

const (
	minContourArea = 500
)

func main() {
	webcam, err := gocv.OpenVideoCapture(0)
	if err != nil {
		log.Fatalf("Error opening video capture device: %v", err)
	}
	defer webcam.Close()

	window := gocv.NewWindow("Motion Detection Preview")
	defer window.Close()

	img := gocv.NewMat()
	defer img.Close()

	prevImg := gocv.NewMat()
	defer prevImg.Close()

	delta := gocv.NewMat()
	defer delta.Close()

	threshold := gocv.NewMat()
	defer threshold.Close()

	fmt.Println("Starting motion detection... Press Ctrl+C to stop.")

	for {
		if ok := webcam.Read(&img); !ok {
			fmt.Printf("Device closed\n")
			return
		}
		if img.Empty() {
			continue
		}

		// Convert to grayscale and blur to reduce noise
		gray := gocv.NewMat()
		gocv.CvtColor(img, &gray, gocv.ColorBGRToGray)
		gocv.GaussianBlur(gray, &gray, image.Pt(21, 21), 0, 0, gocv.BorderDefault)

		if prevImg.Empty() {
			gray.CopyTo(&prevImg)
			gray.Close()
			continue
		}

		gocv.AbsDiff(prevImg, gray, &delta)
		gocv.Threshold(delta, &threshold, 25, 255, gocv.ThresholdBinary)
		gocv.Dilate(threshold, &threshold, gocv.GetStructuringElement(gocv.MorphRect, image.Pt(3, 3)))

		contours := gocv.FindContours(threshold, gocv.RetrievalExternal, gocv.ChainApproxSimple)
		for i := 0; i < contours.Size(); i++ {
			if gocv.ContourArea(contours.At(i)) < minContourArea {
				continue
			}

			rect := gocv.BoundingRect(contours.At(i))
			gocv.Rectangle(&img, rect, color.RGBA{G: 255, A: 255}, 2)

			log.Printf("Motion detected")
		}

		window.IMShow(img)
		if window.WaitKey(1) >= 0 {
			break
		}

		gray.CopyTo(&prevImg)
		gray.Close()

		//time.Sleep(1000 * time.Millisecond)
	}
}
