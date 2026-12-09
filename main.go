package main

import (
	"fmt"
	"log"
	"math"
	"slices"
	"strconv"
	"strings"

	bc "github.com/gehtsoft-usa/go_ballisticcalc"
	"github.com/gehtsoft-usa/go_ballisticcalc/bmath/unit"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

type Load struct {
	Name           string
	BC             float64
	FPS            float64
	Weight         float64
	Zero           float64
	HeightOverBore float64
}

var (
	loads = []Load{
		{Name: "custom", BC: 0.1, FPS: 1000, Weight: 0, Zero: 0, HeightOverBore: 0},
		// 300BLK
		{Name: "7.62x35 220gr Berrys", BC: 0.508, FPS: 1050, Weight: 220, Zero: 100, HeightOverBore: 1.5},
		{Name: "7.62x35 147gr FMJBT", BC: 0.415, FPS: 1900, Weight: 147, Zero: 100, HeightOverBore: 1.5},
		{Name: "7.62x35 125gr OTM", BC: 0.267, FPS: 2185, Weight: 125, Zero: 100, HeightOverBore: 1.5},
		// 5.56
		{Name: "5.56x45 77gr OTM", BC: 0.367, FPS: 2700, Weight: 77, Zero: 100, HeightOverBore: 1.5},
		{Name: "5.56x45 62gr Green Tip", BC: 0.302, FPS: 2950, Weight: 62, Zero: 100, HeightOverBore: 1.5},
		{Name: "5.56x45 55gr FMJBT", BC: 0.243, FPS: 3100, Weight: 55, Zero: 100, HeightOverBore: 1.5},
		{Name: "5.56x45 55gr SPBT", BC: 0.235, FPS: 3100, Weight: 55, Zero: 100, HeightOverBore: 1.5},
		// 308win
		{Name: "308win 150gr fusion SP", BC: 0.414, FPS: 2820, Weight: 150, Zero: 100, HeightOverBore: 1.5},
		{Name: "308win 180gr fusion SP", BC: 0.503, FPS: 2600, Weight: 180, Zero: 100, HeightOverBore: 1.5},
		// 9x19
		{Name: "9x19 XRG-D", BC: 0.132, FPS: 1312, Weight: 100, Zero: 25, HeightOverBore: 0.6},

		//{Name: "", BC: 0, FPS: 0, Weight: 0, Zero: 0, HeightOverBore: 0},
	}
)

func energyFtLbs(weightGrains, velocityFPS float64) float64 {
	return (weightGrains * math.Pow(velocityFPS, 2)) / 450436.7
}

func dropCalc(load Load) []bc.TrajectoryData {
	ballisticCoeff, err := bc.CreateBallisticCoefficient(load.BC, bc.DragTableG1)
	if err != nil {
		log.Fatal(err)
	}
	bulletWeight, _ := unit.CreateWeight(load.Weight, unit.WeightGrain)
	projectile := bc.CreateProjectile(ballisticCoeff, bulletWeight)
	muzzleVel, _ := unit.CreateVelocity(load.FPS, unit.VelocityFPS)
	ammo := bc.CreateAmmunition(projectile, muzzleVel)
	sightHeight, _ := unit.CreateDistance(load.HeightOverBore, unit.DistanceInch)
	zeroDist, _ := unit.CreateDistance(load.Zero, unit.DistanceYard)
	zero := bc.CreateZeroInfo(zeroDist)
	weapon := bc.CreateWeapon(sightHeight, zero)
	atmo := bc.CreateDefaultAtmosphere()
	calc := bc.CreateTrajectoryCalculator()
	sightAngle := calc.SightAngle(ammo, weapon, atmo)
	maxRange, _ := unit.CreateDistance(400, unit.DistanceYard)
	stepSize, _ := unit.CreateDistance(25, unit.DistanceYard)
	shotParams := bc.CreateShotParameters(sightAngle, maxRange, stepSize)
	wind := bc.CreateNoWind()
	return calc.Trajectory(ammo, weapon, atmo, shotParams, wind)
}

func loadDataString(load Load) string {
	var rs strings.Builder
	rs.WriteString(fmt.Sprintf("%s\n", load.Name))
	rs.WriteString(fmt.Sprintln("------------------------------------------------"))
	rs.WriteString(fmt.Sprintf("%-5s|%-8s|%-8s|%-8s|%-8s|%-10s\n", "Yards", "Drop(in)", "Drop(MOA)", "Drop(Mil)", "Vel(fps)", "Energy(ft/lbs)"))
	rs.WriteString(fmt.Sprintln("------------------------------------------------"))
	for _, point := range dropCalc(load) {
		currVel := point.Velocity().In(unit.VelocityFPS)
		shotDistance := point.TravelledDistance().In(unit.DistanceYard)
		shotDropInch := point.Drop().In(unit.DistanceInch)
		shotDropMoa := point.DropAdjustment().In(unit.AngularMOA)
		shotDropMill := point.DropAdjustment().In(unit.AngularMil)
		if shotDistance == 0 {
			shotDropMoa = 0
			shotDropMill = 0
		}
		rs.WriteString(fmt.Sprintf("%-5.0f|%-8.2f|%-9.2f|%-9.2f|%-8.0f|%-10.0f\n",
			shotDistance, shotDropInch, shotDropMoa, shotDropMill, currVel, energyFtLbs(load.Weight, currVel)))
	}
	return rs.String()
}

func parseFloat(input string) float64 {
	parsedFloat, err := strconv.ParseFloat(input, 64)
	if err != nil {
		log.Printf("failed to parse float value: %s", input)
		return 0
	}
	return parsedFloat
}

func main() {
	fyneApp := app.New()
	window := fyneApp.NewWindow("Bullet Drop")
	window.Resize(fyne.NewSize(400, 250))
	// Global load data text area
	loadDataText := widget.NewTextGrid()
	loadDataText.SetText("LoadData")
	// custom entry
	customSeparator := widget.NewSeparator()
	customVbox := container.NewVBox()

	customName := widget.NewLabel("Load Name:")
	customVbox.Add(customName)
	customNameEntry := widget.NewEntry()
	customNameEntry.SetPlaceHolder("Custom Load Name")
	customVbox.Add(customNameEntry)

	customBcLabel := widget.NewLabel("Ballistic Coefficient:")
	customVbox.Add(customBcLabel)
	customBcEntry := widget.NewEntry()
	customBcEntry.SetPlaceHolder("0.000")
	customVbox.Add(customBcEntry)

	customVelocityLabel := widget.NewLabel("Velocity(FPS):")
	customVbox.Add(customVelocityLabel)
	customVelocityEntry := widget.NewEntry()
	customVelocityEntry.SetPlaceHolder("1050")
	customVbox.Add(customVelocityEntry)

	customWeightLabel := widget.NewLabel("Weight(Grains):")
	customVbox.Add(customWeightLabel)
	customWeightEntry := widget.NewEntry()
	customWeightEntry.SetPlaceHolder("147.5")
	customVbox.Add(customWeightEntry)

	customZeroDistanceLabel := widget.NewLabel("Zero distance(Yards):")
	customVbox.Add(customZeroDistanceLabel)
	customZeroDistanceEntry := widget.NewEntry()
	customZeroDistanceEntry.SetPlaceHolder("100")
	customVbox.Add(customZeroDistanceEntry)

	customHeightOverBoreLabel := widget.NewLabel("HeightOverBore(in):")
	customVbox.Add(customHeightOverBoreLabel)
	customHeightOverBoreEntry := widget.NewEntry()
	customHeightOverBoreEntry.SetPlaceHolder("1.5")
	customVbox.Add(customHeightOverBoreEntry)

	customSubmitButton := widget.NewButton("Submit Load", func() {
		cl := Load{}
		// get load name
		cl.Name = customNameEntry.Text
		// get Velocity value
		fpsTextValue := customVelocityEntry.Text
		if fpsTextValue == "" {
			loadDataText.SetText("Please enter FPS value")
			return
		}
		cl.FPS = parseFloat(fpsTextValue)
		// get zero distance
		zeroTextValue := customZeroDistanceEntry.Text
		if zeroTextValue == "" {
			loadDataText.SetText("Please enter Zero distance(Yards)")
			return
		}
		cl.Zero = parseFloat(zeroTextValue)
		// get height over bore value
		heightTextValue := customHeightOverBoreEntry.Text
		if heightTextValue == "" {
			loadDataText.SetText("Please enter HeightOverBore value")
			return
		}
		cl.HeightOverBore = parseFloat(heightTextValue)
		// get projectile weight
		weightTextValue := customWeightEntry.Text
		if weightTextValue == "" {
			loadDataText.SetText("Please enter Weight(Grains)")
			return
		}
		cl.Weight = parseFloat(weightTextValue)
		// get Ballistic Coefficient value
		bcTextValue := customBcEntry.Text
		if bcTextValue == "" {
			loadDataText.SetText("Please enter Bc value")
			return
		}
		cl.BC = parseFloat(bcTextValue)
		if cl.BC == 0 {
			loadDataText.SetText("BC can not be 0")
			return
		}
		// write data to window
		loadDataText.SetText(loadDataString(cl))
	})
	customVbox.Add(customSubmitButton)
	// loadData options
	var loadOptions []string
	for _, load := range loads {
		loadOptions = append(loadOptions, load.Name)
	}
	loadSelect := widget.NewSelect(loadOptions, func(s string) {
		idx := slices.IndexFunc(loads, func(u Load) bool {
			return u.Name == s
		})
		currentLoad := loads[idx]
		customNameEntry.SetText(currentLoad.Name)
		customVelocityEntry.SetText(fmt.Sprintf("%.0f", currentLoad.FPS))
		customBcEntry.SetText(fmt.Sprintf("%.3f", currentLoad.BC))
		customWeightEntry.SetText(fmt.Sprintf("%.0f", currentLoad.Weight))
		customZeroDistanceEntry.SetText(fmt.Sprintf("%.0f", currentLoad.Zero))
		customHeightOverBoreEntry.SetText(fmt.Sprintf("%.1f", currentLoad.HeightOverBore))
		if s != "custom" {
			loadDataText.SetText(loadDataString(currentLoad))

		}
	})
	content := container.NewVBox(
		loadSelect,
		customSeparator,
		customVbox,
		widget.NewSeparator(),
		loadDataText,
	)
	window.SetContent(container.NewPadded(content))
	window.ShowAndRun()
}
