/*
  Haul Commander Mk 2 - 49-key truck dash for a Logitech G27 shifter
  Board: Arduino Pro Micro (ATmega32U4, 5 V / 16 MHz)

  WHAT WINDOWS SEES
    One standard USB game controller with 49 buttons. No drivers needed.
      Left panel  = buttons 1-24
      Right panel = buttons 25-48
      Hazard      = button 49
    Windows' own test page (joy.cpl) only displays the first 32 buttons, so
    use the Serial Monitor to test the rest.
    If a game ignores buttons above 32, set ONE_CONTROLLER to 0 below.

  HOW TO UPLOAD
    1. Arduino IDE > Tools > Board > Arduino AVR Boards > "Arduino Micro"
       (Do not use this setting for a 3.3 V / 8 MHz Pro Micro. That one needs
       SparkFun's board package.)
    2. Tools > Port > pick the port that appears when you plug it in.
    3. Upload. No extra libraries are needed.

  HOW TO TEST
    Open the Serial Monitor and press keys: each press prints its key number and
    name, which should match the number engraved on the wiring board.
    Then press Win+R, type  joy.cpl  and check that buttons 1-32 light up.

  WIRING  (key number = row then column, e.g. 36 = row 3, column 6)
    Rows    1-6 : pins 2, 3, 4, 5, 6, 7
    Columns 1-8 : pins 8, 9, 10, 16, 14, 15, A0, A1
    Hazard      : pin A2 and GND (no diode)
    Each matrix key has a 1N4148 diode, striped end towards the COLUMN wire.
*/

#include <HID.h>

#if !defined(USBCON)
#error "Wrong board selected. Choose Tools > Board > Arduino Micro."
#endif

// ---------------------------------------------------------------- settings --

// 1 = one controller:  left 1-24, right 25-48, hazard 49
// 0 = two controllers: left 1-24 + hazard 25, and right 1-24
#define ONE_CONTROLLER 1

const uint8_t  DEBOUNCE_MS  = 5;    // contact must be steady this long to count
const uint8_t  MIN_PRESS_MS = 40;   // quick taps are held this long so games catch them
const uint8_t  SETTLE_US    = 30;   // wait after switching column, before reading

// ------------------------------------------------------------------ wiring --

const uint8_t ROWS = 6;
const uint8_t COLS = 8;
const uint8_t rowPins[ROWS] = {2, 3, 4, 5, 6, 7};
const uint8_t colPins[COLS] = {8, 9, 10, 16, 14, 15, A0, A1};
const uint8_t HAZARD_PIN = A2;

const uint8_t MATRIX_KEYS = ROWS * COLS;      // 48
const uint8_t HAZARD_KEY  = MATRIX_KEYS;      // index 48
const uint8_t KEY_COUNT   = MATRIX_KEYS + 1;  // 49

// Names are only used by the Serial Monitor test. Order: row 1 col 1-8, row 2...
const char keyNames[KEY_COUNT][18] PROGMEM = {
  // left panel (columns 1-4)                                              right panel (columns 5-8)
  "Spare L",         "Mode",      "Retarder",        "Auto gearbox",       "Lane assist",     "Lane departure",  "Info display",  "Spare R",
  "Nav",             "Diag",      "Engine brake",    "Aux",                "Diff lock",       "Suspension reset","Pages",         "Info cycle",
  "Menu",            "Map",       "Retarder +",      "Engine brake +",     "Front susp up",   "Rear susp up",    "Window L up",   "Window R up",
  "Nav left",        "Nav right", "Retarder -",      "Engine brake -",     "Front susp down", "Rear susp down",  "Window L down", "Window R down",
  "Cruise set",      "Cruise +",  "Truck lift axle", "Trailer lift axle",  "High beam",       "Low beam",        "Coupling lock", "Activate",
  "Adaptive cruise", "Cruise -",  "Hill hold",       "Trailer brake",      "Beacon",          "Wipers",          "Battery",       "Start/Stop",
  "Hazard"
};

// -------------------------------------------------------- USB game controller --

#if ONE_CONTROLLER
const uint8_t CONTROLLERS  = 1;
const uint8_t BUTTON_BYTES = 7;       // 49 buttons + 7 spare bits
#else
const uint8_t CONTROLLERS  = 2;
const uint8_t BUTTON_BYTES = 4;       // up to 32 buttons each
#endif

// The X/Y axes never move. They are there because some software ignores a
// controller that has no axes at all.
#define CONTROLLER(REPORT_ID, BUTTONS, PADDING)                               \
  0x05, 0x01,             /* Usage Page (Generic Desktop)    */               \
  0x09, 0x04,             /* Usage (Joystick)                */               \
  0xA1, 0x01,             /* Collection (Application)        */               \
  0x85, REPORT_ID,        /*   Report ID                     */               \
  0x05, 0x09,             /*   Usage Page (Button)           */               \
  0x19, 0x01,             /*   Usage Minimum (1)             */               \
  0x29, BUTTONS,          /*   Usage Maximum                 */               \
  0x15, 0x00,             /*   Logical Minimum (0)           */               \
  0x25, 0x01,             /*   Logical Maximum (1)           */               \
  0x75, 0x01,             /*   Report Size (1 bit)           */               \
  0x95, BUTTONS,          /*   Report Count                  */               \
  0x81, 0x02,             /*   Input (Data, Variable, Abs)   */               \
  0x95, PADDING,          /*   Report Count                  */               \
  0x81, 0x03,             /*   Input (Constant) - padding    */               \
  0x05, 0x01,             /*   Usage Page (Generic Desktop)  */               \
  0x09, 0x30,             /*   Usage (X)                     */               \
  0x09, 0x31,             /*   Usage (Y)                     */               \
  0x15, 0x81,             /*   Logical Minimum (-127)        */               \
  0x25, 0x7F,             /*   Logical Maximum (127)         */               \
  0x75, 0x08,             /*   Report Size (8 bits)          */               \
  0x95, 0x02,             /*   Report Count (2)              */               \
  0x81, 0x02,             /*   Input (Data, Variable, Abs)   */               \
  0xC0                    /* End Collection                  */

const uint8_t reportDescriptor[] PROGMEM = {
#if ONE_CONTROLLER
  CONTROLLER(1, 49, 7)
#else
  CONTROLLER(1, 25, 7),
  CONTROLLER(2, 24, 8)
#endif
};

struct ControllerReport {
  uint8_t buttons[BUTTON_BYTES];   // lowest bit of the first byte = button 1
  int8_t  x, y;                    // always centred
} __attribute__((packed));

// The descriptor has to be registered before USB starts, which is before
// setup() runs, so it is done from a global object's constructor.
class UsbController {
  public:
    UsbController() {
      static HIDSubDescriptor node(reportDescriptor, sizeof(reportDescriptor));
      HID().AppendDescriptor(&node);
    }
    bool send(uint8_t controller, const ControllerReport &report) {
      return HID().SendReport(controller + 1, &report, sizeof(report)) > 0;
    }
} usb;

// ---------------------------------------------------------------- key state --

struct Key {
  uint8_t  steady;      // ms the contact has disagreed with 'pressed'
  bool     pressed;     // debounced state, as reported to Windows
  uint16_t pressedAt;   // when the current press began
};

Key              keys[KEY_COUNT];
ControllerReport reports[CONTROLLERS];   // starts with everything released
uint8_t          pending = 0xFF;         // bit per controller; send once at start

// Which controller (0 or 1) and which button (1 upwards) a key belongs to.
// Buttons are numbered in reading order: left to right, top to bottom.
void locateKey(uint8_t key, uint8_t &controller, uint8_t &button) {
  if (key == HAZARD_KEY) {
    controller = 0;
    button = ONE_CONTROLLER ? 49 : 25;
    return;
  }
  bool right = key % COLS >= 4;
  controller = (right && !ONE_CONTROLLER) ? 1 : 0;
  button = (key / COLS) * 4 + (key % COLS) % 4 + 1;
  if (right && ONE_CONTROLLER) button += 24;
}

void setButton(uint8_t key, bool pressed) {
  uint8_t controller, button;
  locateKey(key, controller, button);
  uint8_t bit = button - 1;
  bitWrite(reports[controller].buttons[bit / 8], bit % 8, pressed);
  bitSet(pending, controller);
}

void printKey(uint8_t key) {
  if (!Serial.dtr()) return;          // Serial Monitor is not open
  uint8_t controller, button;
  locateKey(key, controller, button);
  if (key == HAZARD_KEY) {
    Serial.print(F("Hazard "));
  } else {
    Serial.print(F("Key "));
    Serial.print(key / COLS + 1);
    Serial.print(key % COLS + 1);
    Serial.print(' ');
  }
  Serial.print(F(" -> "));
  if (!ONE_CONTROLLER) {
    Serial.print(F("controller "));
    Serial.print(controller + 1);
    Serial.print(F(", "));
  }
  Serial.print(F("button "));
  Serial.print(button);
  Serial.print(F("   "));
  Serial.println((const __FlashStringHelper *)keyNames[key]);
}

// Called once per millisecond for every key.
void updateKey(uint8_t index, bool contact, uint16_t now) {
  Key &key = keys[index];
  if (contact == key.pressed) {
    key.steady = 0;
    return;
  }
  if (key.steady < DEBOUNCE_MS) key.steady++;
  if (key.steady < DEBOUNCE_MS) return;
  if (key.pressed && (uint16_t)(now - key.pressedAt) < MIN_PRESS_MS) return;

  key.pressed = contact;
  key.steady = 0;
  if (contact) key.pressedAt = now;
  setButton(index, contact);
  if (contact) printKey(index);
}

void scanKeys(uint16_t now) {
  for (uint8_t col = 0; col < COLS; col++) {
    // Pull one column low. A pressed key then pulls its row low through the diode.
    pinMode(colPins[col], OUTPUT);
    digitalWrite(colPins[col], LOW);
    delayMicroseconds(SETTLE_US);
    uint8_t low = 0;
    for (uint8_t row = 0; row < ROWS; row++) {
      if (digitalRead(rowPins[row]) == LOW) bitSet(low, row);
    }
    pinMode(colPins[col], INPUT);     // let go of the column before the next one

    for (uint8_t row = 0; row < ROWS; row++) {
      updateKey(row * COLS + col, bitRead(low, row), now);
    }
  }
  updateKey(HAZARD_KEY, digitalRead(HAZARD_PIN) == LOW, now);
}

// --------------------------------------------------------------------- main --

void setup() {
  for (uint8_t i = 0; i < ROWS; i++) pinMode(rowPins[i], INPUT_PULLUP);
  for (uint8_t i = 0; i < COLS; i++) pinMode(colPins[i], INPUT);
  pinMode(HAZARD_PIN, INPUT_PULLUP);
  Serial.begin(115200);
}

void loop() {
  static uint16_t lastScan = 0;
  uint16_t now = millis();
  if (now == lastScan) return;        // scan once per millisecond
  lastScan = now;

  scanKeys(now);

  // Only talk to Windows when something changed. If a send fails (for example
  // while the PC is asleep) it stays pending and is tried again.
  for (uint8_t c = 0; c < CONTROLLERS; c++) {
    if (bitRead(pending, c) && usb.send(c, reports[c])) bitClear(pending, c);
  }
}
