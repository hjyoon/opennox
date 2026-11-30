package legacy

import "github.com/opennox/opennox/v1/client/gui"

var serverPerformanceWindow *gui.Window

func Get_dword_5d4594_1316972() *gui.Window { return serverPerformanceWindow }

func Sub_4BE610() { closeServerPerformanceWindow() }

func closeServerPerformanceWindow() {
	if root := serverPerformanceWindow; root != nil {
		root.StackPop()
		destroyClientWindow(root)
		serverPerformanceWindow = nil
		GetClient().Cli().GUI.Focus(nil)
	}
}

func closeServerGeneralWindow() {
	if serverGeneralWindow != nil {
		destroyClientWindow(serverGeneralWindow)
	}
	serverGeneralWindow = nil
	closeServerPerformanceWindow()
}
