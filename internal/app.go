package internal

import (
	"embed"
	"fmt"
	"seegolauncher/internal/locales"
	"seegolauncher/internal/services"
	"seegolauncher/internal/utils"
	"time"

	"github.com/charmbracelet/log"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// var Version = "1.0.0"

const (
	Tray int = iota
	Show
	Minimized
	Maximized
)

type App struct {
	app               *application.App
	icon              []byte
	tray              *application.SystemTray
	config            *services.Config
	appState          int
	window            *application.WebviewWindow
	view              string
	dialog            *application.MessageDialog
	trayNotified      bool
	listenRefreshNews chan struct{}
	name              string
	version           string
}

func (a *App) Run() error {
	return a.app.Run()
}

/* func (a *App) InitUpdater() error {
	gh, err := github.New(github.Config{
		Repository: "bxn4/seego-launcher",
		Prerelease: false,
	})
	if err != nil {
		return err
	}
	return a.app.Updater.Init(updater.Config{
		CurrentVersion: Version,
		Providers:      []updater.Provider{gh},
	})
}

func (a *App) CheckForLatestVersion() error {
	info, err := a.app.Updater.Check(context.Background())
	if err != nil {
		log.Info("Update: %v", err)
		return err
	}
	if info != nil {
		log.Info("Update available: %+v", info)
	}
	return nil
} */

func (a *App) Error(key any, message string) {
	utils.SaveLog()
	textToShow := message
	if key != nil {
		textToShow = services.LocalizationService().Get(fmt.Sprint(key), a.config.GetLanguage())
	}

	dialog := a.app.Dialog.Error().
		SetTitle(a.name).
		SetMessage(fmt.Sprintf(textToShow, utils.LogFileName))

	button := dialog.AddButton("OK")
	button.OnClick(func() {
		a.Quit()
	})

	dialog.SetDefaultButton(button)
	a.dialog = dialog
	dialog.Show()
}

func (a *App) Quit() {
	log.Info("App quit called, quiting")
	close(a.listenRefreshNews)
	a.app.Quit()
}

func (a *App) OnReady() {
	a.window.Show()

	done := make(chan error, 1)

	go func() {
		err := services.LoadCache()
		if err != nil {
			log.Errorf("Failed to load cache: %s", err)
			a.Error(locales.AppError, "")
		}
		done <- err
	}()

	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	timeout := time.NewTimer(time.Minute) // sometimes the site is slow.
	defer timeout.Stop()

waitForCache:
	for {
		select {
		case err := <-done:
			if err != nil {
				return
			}

			break waitForCache

		case <-ticker.C:
			a.EmitEvent(SplashSetProgress, utils.CurrentLoadingProgress)

		case <-timeout.C:
			a.Quit()
			return
		}
	}

	newsTicker := time.NewTicker(1 * time.Hour)
	a.listenRefreshNews = make(chan struct{})

	go func() {
		for {
			select {
			case <-newsTicker.C:
				hasNewsRefreshed, _ := services.RefreshNews()
				if hasNewsRefreshed {
					a.EmitEvent(NewsFeedUpdated, nil)
				}

			case <-a.listenRefreshNews:
				newsTicker.Stop()
				return
			}
		}
	}()

	// after splash
	a.window.SetAlwaysOnTop(false)

	a.EmitEvent(AppReady, nil)

	if !a.config.GetTermsAccepted() {
		seeGOInfo1 := services.LocalizationService().Get(locales.SeeGOInfo1, a.config.GetLanguage())
		seeGOInfo2 := services.LocalizationService().Get(locales.SeeGOInfo2, a.config.GetLanguage())
		seeGOInfo3 := services.LocalizationService().Get(locales.SeeGOInfo3, a.config.GetLanguage())
		seeGOInfo4 := services.LocalizationService().Get(locales.SeeGOInfo4, a.config.GetLanguage())
		a.app.Dialog.Info().SetTitle("SeeGO Launcher").SetMessage(fmt.Sprintf("%s\n\n%s\n%s\n%s", seeGOInfo1, seeGOInfo2, seeGOInfo3, seeGOInfo4)).Show()
		log.Debug("Terms is not accepted, showing the terms window")

		a.SetView(620, 480, AppNavigate, "terms")
		a.window.Center()
		return
	}

	// hide until all of the images loaded (converted to blob)
	a.window.Hide()

	a.SetView(1200, int(1200/(16.0/9.0)), AppNavigate, "main")
	a.window.Center()

	time.AfterFunc(2500*time.Millisecond, func() {
		if !a.window.IsVisible() {
			a.window.Show()
			log.Warnf("Images not loaded in time, force showing the main view")
		}
	})
}

func (a *App) CreateNewWindow(options application.WebviewWindowOptions) *application.WebviewWindow {
	window := a.app.Window.NewWithOptions(options)

	window.OnWindowEvent(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if a.view != "main" {
			log.Debug("Application closed on not main view")
			e.Cancel()
			a.Quit()
			return
		}

		e.Cancel()
		a.ToTray()
	})

	window.OnWindowEvent(events.Common.WindowRestore, func(e *application.WindowEvent) {
		a.window.Show()
		a.EmitEvent(AppActive, nil)
	})

	return window
}

func (a *App) ToTray() {
	// close(a.listenRefreshNews)

	a.window.Hide()
	a.appState = Tray
	log.Debug("App minimized to tray")

	if !a.trayNotified {
		a.trayNotified = true
		utils.Notify(services.LocalizationService().Get(locales.LauncherMinimized, a.config.GetLanguage()), a.icon, locales.LauncherMinimized)
	}
}

func (a *App) RestoreFromTray() {
	/*ticker := time.NewTicker(1 * time.Hour)
	a.listenRefreshNews = make(chan struct{})
	go func() {
		for {
			select {
			case <-ticker.C:
				hasNewsRefreshed, _ := services.RefreshNews()
				if hasNewsRefreshed {
					a.EmitEvent(NewsFeedUpdated, nil)
				}
			case <-a.listenRefreshNews:
				ticker.Stop()
				return
			}
		}
	}() */

	a.window.UnMinimise()
	a.window.Show()
	a.window.Focus()
	a.appState = Show

	log.Debug("App restored from tray")

	a.EmitEvent(AppActive, nil)
}

func (a *App) Minimize() {
	a.window.Minimise()
	a.appState = Minimized

	log.Debug("App minimized to tray")

	a.EmitEvent(AppNotActive, nil)
}

func (a *App) SetView(w, h int, n, v string) {
	a.window.SetSize(w, h)
	a.app.Event.Emit(n, v)
	a.view = v
}

func CreateApp(assets embed.FS, icon []byte) App {
	app := App{appState: Show, dialog: nil, name: "SeeGO Launcher", version: "1.0.0"}
	app.config = services.ConfigService()

	app.app = application.New(application.Options{
		Name:        "seego-launcher",
		Description: "Opensource alternative launcher for SeeRPG server",
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: "com.bxn4.seegolauncher",
			OnSecondInstanceLaunch: func(data application.SecondInstanceData) {
				log.Debug("Tried to open a new instance, but its already running. Showing the existing instance.")
				switch app.appState {
				case Tray:
					app.RestoreFromTray()
				default:
					app.window.Focus()
					app.window.Flash(true)
				}
			},
		},
		Services: []application.Service{
			application.NewService(services.LocalizationService()),
			application.NewService(services.ConfigService()),
			application.NewService(&services.CacheService{}),
			application.NewService(&services.API{}),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
	})

	app.RegisterListeners()

	log.Info("Created the new app!")

	app.window = app.CreateNewWindow(application.WebviewWindowOptions{
		Title:                      "SeeGO Launcher",
		Width:                      476,
		Height:                     300,
		Frameless:                  true,
		AlwaysOnTop:                true,
		DisableResize:              true,
		BackgroundColour:           application.NewRGB(52, 58, 64),
		URL:                        "/",
		Hidden:                     true,
		DevToolsEnabled:            false,
		DefaultContextMenuDisabled: true,
	})

	app.icon = icon

	app.CreateSysTray(icon)

	/* err := app.InitUpdater()
	if err != nil {
		log.Error(err)
	}

	app.CheckForLatestVersion() */

	return app
}

func (a *App) CreateSysTray(icon []byte) {
	systray := a.app.SystemTray.New()
	systray.SetLabel(a.name)
	systray.SetIcon(icon)
	systray.OnDoubleClick(func() {
		switch a.appState {
		case Tray:
			a.RestoreFromTray()
		default:
			a.window.Focus()
			a.window.Flash(true)
		}
	})

	menu := a.app.NewMenu()
	menu.Add("SeeGO Launcher")
	menu.AddSeparator()
	menu.Add("Show").OnClick(func(ctx *application.Context) {
		switch a.appState {
		case Tray:
			a.RestoreFromTray()
		default:
			a.window.Focus()
			a.window.Flash(true)
		}
	})

	menu.Add("Quit").OnClick(func(ctx *application.Context) {
		a.app.Quit()
	})
	systray.SetMenu(menu)

	log.Info("Created the Systray!")
}

func (a *App) RegisterListeners() {
	a.app.Event.On(DomReady, func(e *application.CustomEvent) {
		log.Debug("Dom is ready to show!")
		a.OnReady()
	})

	a.app.Event.On(TermsAccept, func(e *application.CustomEvent) {
		a.config.SetTermsAccepted()
		a.SetView(1200, int(1200/(16.0/9.0)), AppNavigate, "main")
		a.window.Center()
	})

	a.app.Event.On(TermsDecline, func(e *application.CustomEvent) {
		a.window.SetIgnoreMouseEvents(true)
		if a.dialog == nil {
			dialog := a.app.Dialog.Warning().
				SetTitle(services.LocalizationService().Get(locales.TermsDeclinedTitle, a.config.GetLanguage())).
				SetMessage(services.LocalizationService().Get(locales.TermsDeclinedContent, a.config.GetLanguage()))

			ok := dialog.AddButton("Ok")
			ok.OnClick(
				func() {
					a.Quit()
				})

			dialog.SetDefaultButton(ok)

			a.dialog = dialog
		}

		a.dialog.Show()
	})

	a.app.Event.On(InfoFeedbackEvent, func(e *application.CustomEvent) {
		log.Info(e.Data)
	})

	a.app.Event.On(DebugFeedbackEvent, func(e *application.CustomEvent) {
		log.Debug(e.Data)
	})

	a.app.Event.On(AppMinimize, func(e *application.CustomEvent) {
		a.Minimize()
	})

	a.app.Event.On(AppClose, func(e *application.CustomEvent) {
		a.ToTray()
	})

	a.app.Event.On(ImagesLoaded, func(e *application.CustomEvent) {
		a.window.Show()
	})

}

func (a *App) EmitEvent(name string, data any) {
	a.window.EmitEvent(name, data)
}
