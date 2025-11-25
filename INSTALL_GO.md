# Installing Go on Windows

## Option 1: Installer (Recommended)

1. **Download Go**:
   - Go to: https://golang.org/dl/
   - Download: `go1.21.x.windows-amd64.msi` (latest version)

2. **Run the Installer**:
   - Double-click the downloaded `.msi` file
   - Follow the installation wizard
   - **Important**: Check "Add to PATH" during installation
   - Default installation path: `C:\Program Files\Go`

3. **Verify Installation**:
   - Open a **NEW** PowerShell or Command Prompt window
   - Run: `go version`
   - You should see: `go version go1.21.x windows/amd64`

4. **Test in Project**:
   ```bash
   cd C:\Intern_Projects\DBMS\backend
   go mod download
   go run main.go
   ```

## Option 2: Winget (Windows Package Manager)

If you have winget installed:
```bash
winget install GoLang.Go
```

## If Go is Already Installed but Not in PATH

1. Find where Go is installed (usually `C:\Program Files\Go\bin`)
2. Add it to PATH:
   - Press `Win + R`, type `sysdm.cpl`, press Enter
   - Click "Environment Variables"
   - Under "System Variables", select "Path", click "Edit"
   - Click "New", add: `C:\Program Files\Go\bin`
   - Click OK on all dialogs
3. Restart your terminal/PowerShell

## Alternative: Use Chocolatey

If you have Chocolatey package manager:
```bash
choco install golang
```

## After Installation

1. **Restart your terminal/PowerShell**
2. Navigate to backend:
   ```bash
   cd C:\Intern_Projects\DBMS\backend
   ```
3. Run:
   ```bash
   go version  # Verify it works
   go mod download
   go run main.go
   ```

## Troubleshooting

### "go: not found" after installation
- Restart your terminal
- Check PATH: `echo $env:PATH` (PowerShell) or `echo %PATH%` (CMD)
- Restart your computer if needed

### Download Issues
- Try downloading from: https://golang.org/dl/
- Use a different browser or download manager

### Still Having Issues?
1. Uninstall Go
2. Download fresh installer
3. Run as Administrator
4. Make sure to check "Add to PATH"

## Next Steps After Installation

Once Go is installed, continue with the backend setup:

1. Create `.env` file in `backend` folder
2. Run `go mod download`
3. Run `go run main.go`

The server should start on `http://localhost:8080`

