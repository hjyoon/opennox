package legacy

import "github.com/opennox/opennox/v1/client/gui"

var serverPerformanceWindow *gui.Window // PE32 00715E00. Published by 004BE01F.

func ServerPerformanceWindow_715E00() *gui.Window { return serverPerformanceWindow }

func CloseServerPerformanceOptions_4BE610() {
	if root := serverPerformanceWindow; root != nil {
		root.StackPop()
		destroyClientWindow(root)
		serverPerformanceWindow = nil
		GetClient().Cli().GUI.Focus(nil)
	}
}

func closeServerGeneral_4AD820() {
	if serverGeneralWindow != nil {
		destroyClientWindow(serverGeneralWindow)
	}
	serverGeneralWindow = nil
	CloseServerPerformanceOptions_4BE610()
}
