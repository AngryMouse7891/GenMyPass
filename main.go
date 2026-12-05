package main

import (
	"errors"
	"strconv"

	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"github.com/atotto/clipboard"
)

func main() {
	a := app.New()
	w := a.NewWindow("GenMyPass")

	label := widget.NewLabel("密码位数（至少为8）")
	entry := widget.NewEntry()
	entry.SetPlaceHolder("输入密码位数")

	res := widget.NewEntry()

	res.Disable()

	// Border：label 固定左侧，entry 自动占满剩余宽度
	row1 := container.NewBorder(nil, nil, label, nil, entry)

	check1 := widget.NewCheck("数字0~9", nil)
	check2 := widget.NewCheck("大写字母", nil)
	check3 := widget.NewCheck("小写字母", nil)
	check4 := widget.NewCheck("符号（!@#$）", nil)
	
	err1 := errors.New("密码位数小于8！")
	err2 := errors.New("四种字符中必须选择至少一种！")

	btn := widget.NewButton("生成", func() {
		if len(label.Text)<8{
			dialog.ShowError(err1,w)
		} else if !check1.Checked && !check2.Checked && !check3.Checked && !check4.Checked {
			dialog.ShowError(err2,w)
		} else {
			digits, err := strconv.Atoi(entry.Text)
			if err != nil {
				dialog.ShowError(err,w)
				return
			}
			res.SetText(PwdGen(digits,check1.Checked,check2.Checked,check3.Checked,check4.Checked))
		}
	})

	row2 := container.NewHBox(
		check1,
		check2,
		check3,
		check4,
	)

	// Border：label 固定左侧，entry 自动占满剩余宽度
	row3 := container.NewBorder(nil, nil, widget.NewLabel("结果"), nil, res)

	row4 := container.NewHBox(
		widget.NewButton("复制", func() {
			err := clipboard.WriteAll(res.Text)
			if err != nil {
				dialog.ShowError(err,w)
			}
	}))

	// VBox：垂直排列；HBox：水平排列
	w.SetContent(container.NewVBox(
		row1,
		row2,
		btn,
		widget.NewSeparator(),
		row3,
		row4,
	))

	w.ShowAndRun()
}