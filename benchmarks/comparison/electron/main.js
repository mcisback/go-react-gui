const { app, BrowserWindow } = require('electron')
app.whenReady().then(() => { const w = new BrowserWindow({ width: 800, height: 600, title: 'Counter' }); w.setMenu(null); w.loadFile('index.html') })
app.on('window-all-closed', () => app.quit())
