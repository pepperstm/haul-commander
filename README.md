# Haul Commander software

Programs for two 3D-printed button boxes for Euro Truck Simulator 2 and American Truck Simulator:

- **Haul Commander Mk 2**: 49 keys around a Logitech G27 shifter
- **Haul Commander HCAS** (Auxiliary Control System): a standalone 64-button dash

The print files and workshop manuals are on Printables.

## What is here

| Folder | Contents |
| --- | --- |
| `downloads` | Haul Commander Setup for Windows and Linux, ready to run |
| `firmware/HaulCommanderHCAS` | Arduino program for the HCAS |
| `firmware/HaulCommander` | Arduino program for the Mk 2 |
| `setup` | Source code for Haul Commander Setup (Go) |

## 1. Load the Arduino program

You need an Arduino Pro Micro, 5 V / 16 MHz (ATmega32U4).

1. Download this repository with **Code > Download ZIP** and unzip it.
2. Open the `.ino` file for your model in the Arduino IDE.
3. Choose **Tools > Board > Arduino AVR Boards > Arduino Micro**, then choose the port.
4. Upload. No extra libraries are needed.

The computer then sees a standard USB game controller, with no drivers to install.

Do not use the Arduino Micro setting for a 3.3 V / 8 MHz Pro Micro. That board needs SparkFun's board package.

## 2. Assign the keys in the game

Haul Commander Setup assigns every default key for you.

1. Start the game once, open your profile, then quit the game completely.
2. Connect your Haul Commander.
3. Unzip [Haul-Commander-Setup.zip](downloads/Haul-Commander-Setup.zip) and run it:
   - **Windows:** double-click `HaulCommanderSetup.exe`. If Windows says it protected your PC, choose **More info**, then **Run anyway**. The program is not signed with a paid certificate.
   - **Linux (64-bit PC):** run `chmod +x haulcommander-setup`, then `./haulcommander-setup`. It finds the Linux game and the Windows game run through Proton.
4. Choose your model, game and profile, then **Assign the default keys**.

Your wheel, pedals and keyboard keys stay as they are. The program works offline, changes only the game's controls file, and makes a backup first. To undo everything, run it again and choose **Put back the controls**.

## Status

First release. The setup program has been tested on sample control files, but not yet with a finished unit in the game. If something goes wrong, please open an issue and say which model, game and operating system you use.

## Build the setup program yourself

You need Go 1.21 or later.

```sh
cd setup
go test ./...
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w" -o HaulCommanderSetup.exe .
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o haulcommander-setup .
```

## Licence

The software here and the print files on Printables are licensed under [Creative Commons Attribution-NonCommercial 4.0 International](https://creativecommons.org/licenses/by-nc/4.0/) (CC BY-NC 4.0). You can use, share and adapt them if you give credit and do not use them commercially. The full terms are in [LICENSE](LICENSE).
