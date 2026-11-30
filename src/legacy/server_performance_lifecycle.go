package legacy

import "github.com/opennox/opennox/v1/client/gui"

var serverPerformanceWindow *gui.Window

func Get_dword_5d4594_1316972() *gui.Window { return serverPerformanceWindow }

func Sub_4BE610() { closeServerPerformanceWindow() }

func closeServerPerformanceWindow() {
	if root := serverPerformanceWindow; root != nil {
		root.StackPop()
		root.Destroy()
		serverPerformanceWindow = nil
		GetClient().Cli().GUI.Focus(nil)
	}
}

func closeServerGeneralWindow() {
	serverGeneralWindow.Destroy()
	serverGeneralWindow = nil
	closeServerPerformanceWindow()
}
