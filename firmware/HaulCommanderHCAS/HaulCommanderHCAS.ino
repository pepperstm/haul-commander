/*
  Haul Commander HCAS - standalone truck dash (48 keys, hazard, F1-F8, D-pad, dial)
  Board: Arduino Pro Micro (ATmega32U4, 5 V / 16 MHz)

  WHAT WINDOWS SEES
    One standard USB game controller with 64 buttons. No drivers needed.
      Left block   = buttons 1-24         D-pad up, right, down, left = 58-61
      Right block  = buttons 25-48        Dial press                  = 62
      Hazard       = button 49            Dial clockwise, one per click = 63
      F1-F8        = buttons 50-57        Dial anticlockwise            = 64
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
    Open the Serial Monitor, press keys and turn the dial: each one prints its
    number and name. Key numbers match those engraved on the wiring boards.

  WIRING  (key number = row then column, e.g. 36 = row 3, column 6)
    Rows    1-8 : pins 2, 3, 4, 5, 6, 7, A2, A3
    Columns 1-8 : pins 8, 9, 10, 16, 14, 15, A0, A1
    Row 7       : F1-F8 on columns 1-8
    Row 8       : D-pad up, right, down, left on columns 1-4,
                  hazard on column 5 (both switches together), dial press on column 6
    Dial turn   : A to pin 0 (RXI), B to pin 1 (TXO), middle leg C to GND
    Every matrix switch has a 1N4148 diode, striped end towards the COLUMN wire.
    The two hazard switches share one diode.
*/

#include <HID.h>

#if !defined(USBCON)
#error "Wrong board selected. Choose Tools > Board > Arduino Micro."
#endif

// ---------------------------------------------------------------- settings --

// 1 = one controller:  64 buttons, numbered as above
// 0 = two controllers: left 1-24, hazard 25, D-pad 26-29, dial 30-32,
//                      and right 1-24, F1-F8 25-32
#define ONE_CONTROLLER 1

const uint8_t  DEBOUNCE_MS  = 5;    // contact must be steady this long to count
const uint8_t  MIN_PRESS_MS = 40;   // quick taps are held this long so games catch them
const uint8_t  SETTLE_US    = 30;   // wait after switching column, before reading
const uint8_t  DIAL_STEPS   = 4;    // 4 suits most EC11 dials; use 2 if it takes two clicks to count
const uint8_t  DIAL_ON_MS   = 40;   // each dial click is sent as a button press this long
const uint8_t  DIAL_OFF_MS  = 25;   // with this gap after it
const bool     DIAL_REVERSE = false; // true if the dial counts the wrong way round

// ------------------------------------------------------------------ wiring --

const uint8_t ROWS = 8;
const uint8_t COLS = 8;
const uint8_t rowPins[ROWS] = {2, 3, 4, 5, 6, 7, A2, A3};
const uint8_t colPins[COLS] = {8, 9, 10, 16, 14, 15, A0, A1};
const uint8_t DIAL_A = 0;
const uint8_t DIAL_B = 1;

const uint8_t MATRIX_KEYS = ROWS * COLS;      // 64 places, 62 of them used
const uint8_t PANEL_KEYS  = 48;               // rows 1-6
const uint8_t F_KEYS      = 48;               // row 7
const uint8_t DPAD_KEYS   = 56;               // row 8, columns 1-4
const uint8_t HAZARD_KEY  = 60;               // row 8, column 5
const uint8_t DIAL_PRESS  = 61;               // row 8, column 6
const uint8_t DIAL_RIGHT  = 62;               // not wired: these two places are
const uint8_t DIAL_LEFT   = 63;               // borrowed for the two dial directions
const uint8_t KEY_COUNT   = MATRIX_KEYS;

// Names are only used by the Serial Monitor test. Order: row 1 col 1-8, row 2...
const char keyNames[KEY_COUNT][19] PROGMEM = {
  // left panel (columns 1-4)                                              right panel (columns 5-8)
  "Spare L",         "Mode",      "Retarder",        "Auto gearbox",       "Lane assist",     "Lane departure",  "Info display",  "Spare R",
  "Nav",             "Diag",      "Engine brake",    "Aux",                "Diff lock",       "Suspension reset","Pages",         "Info cycle",
  "Menu",            "Map",       "Retarder +",      "Engine brake +",     "Front susp up",   "Rear susp up",    "Window L up",   "Window R up",
  "Nav left",        "Nav right", "Retarder -",      "Engine brake -",     "Front susp down", "Rear susp down",  "Window L down", "Window R down",
  "Cruise set",      "Cruise +",  "Truck lift axle", "Trailer lift axle",  "High beam",       "Low beam",        "Coupling lock", "Activate",
  "Adaptive cruise", "Cruise -",  "Hill hold",       "Trailer brake",      "Beacon",          "Wipers",          "Battery",       "Start/Stop",
  "F1", "F2", "F3", "F4", "F5", "F6", "F7", "F8",
  "D-pad up", "D-pad right", "D-pad down", "D-pad left", "Hazard", "Dial press", "Dial clockwise", "Dial anticlockwise"
};

// -------------------------------------------------------- USB game controller --

#if ONE_CONTROLLER
const uint8_t CONTROLLERS  = 1;
const uint8_t BUTTON_BYTES = 8;       // 64 buttons
#else
const uint8_t CONTROLLERS  = 2;
const uint8_t BUTTON_BYTES = 4;       // 32 buttons each
#endif

// The X/Y axes never move. They are there because some software ignores a
// controller that has no axes at all.
#define CONTROLLER(REPORT_ID, BUTTONS)                                        \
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
  CONTROLLER(1, 64)
#else
  CONTROLLER(1, 32),
  CONTROLLER(2, 32)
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
// Panel keys are numbered in reading order: left to right, top to bottom.
void locateKey(uint8_t key, uint8_t &controller, uint8_t &button) {
  controller = 0;
  if (key < PANEL_KEYS) {
    bool right = key % COLS >= 4;
    button = (key / COLS) * 4 + (key % COLS) % 4 + 1;
    if (right && ONE_CONTROLLER) button += 24;
    if (right && !ONE_CONTROLLER) controller = 1;
  } else if (key < DPAD_KEYS) {                       // F1-F8
    button = key - F_KEYS + (ONE_CONTROLLER ? 50 : 25);
    if (!ONE_CONTROLLER) controller = 1;
  } else if (key == HAZARD_KEY) {
    button = ONE_CONTROLLER ? 49 : 25;
  } else if (key < HAZARD_KEY) {                      // D-pad
    button = key - DPAD_KEYS + (ONE_CONTROLLER ? 58 : 26);
  } else {                                            // dial press, right, left
    button = key - DIAL_PRESS + (ONE_CONTROLLER ? 62 : 30);
  }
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
  if (key >= DIAL_RIGHT) {
    Serial.print(F("Dial   "));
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
      uint8_t key = row * COLS + col;
      if (key < DIAL_RIGHT) updateKey(key, bitRead(low, row), now);
    }
  }
}

// -------------------------------------------------------------------- dial --

volatile int8_t dialSteps = 0;       // quarter steps since the last full click
volatile int8_t dialClicks = 0;      // clicks waiting to be sent, + = clockwise
volatile uint8_t dialState = 3;

// Runs the instant either dial contact changes, so fast turns are not missed.
// Impossible jumps and contact bounce add up to nothing.
void dialMoved() {
  static const int8_t step[16] = {0, 1, -1, 0, -1, 0, 0, 1, 1, 0, 0, -1, 0, -1, 1, 0};
  uint8_t state = (digitalRead(DIAL_A) << 1) | digitalRead(DIAL_B);
  dialSteps += step[(dialState << 2) | state];
  dialState = state;
  bool resting = state == 3 || (DIAL_STEPS == 2 && state == 0);
  if (!resting) return;
  // Count at the click position; being one step short still counts.
  if (dialSteps >= DIAL_STEPS - 1 && dialClicks < 20) dialClicks++;
  if (dialSteps <= 1 - DIAL_STEPS && dialClicks > -20) dialClicks--;
  dialSteps = 0;
}

// Turns waiting clicks into button presses, one after another.
void updateDial(uint16_t now) {
  static uint8_t  held = 0;          // key being held, 0 = none
  static uint16_t since = 0;
  static bool     gap = false;
  if (held) {
    if ((uint16_t)(now - since) < DIAL_ON_MS) return;
    setButton(held, false);
    held = 0; gap = true; since = now;
    return;
  }
  if (gap && (uint16_t)(now - since) < DIAL_OFF_MS) return;
  gap = false;
  noInterrupts();
  int8_t clicks = dialClicks;
  if (clicks > 0) dialClicks--;
  if (clicks < 0) dialClicks++;
  interrupts();
  if (clicks == 0) return;
  held = ((clicks > 0) != DIAL_REVERSE) ? DIAL_RIGHT : DIAL_LEFT;
  since = now;
  setButton(held, true);
  printKey(held);
}

// --------------------------------------------------------------------- main --

void setup() {
  for (uint8_t i = 0; i < ROWS; i++) pinMode(rowPins[i], INPUT_PULLUP);
  for (uint8_t i = 0; i < COLS; i++) pinMode(colPins[i], INPUT);
  pinMode(DIAL_A, INPUT_PULLUP);
  pinMode(DIAL_B, INPUT_PULLUP);
  delay(2);
  dialState = (digitalRead(DIAL_A) << 1) | digitalRead(DIAL_B);
  attachInterrupt(digitalPinToInterrupt(DIAL_A), dialMoved, CHANGE);
  attachInterrupt(digitalPinToInterrupt(DIAL_B), dialMoved, CHANGE);
  Serial.begin(115200);
}

void loop() {
  static uint16_t lastScan = 0;
  uint16_t now = millis();
  if (now == lastScan) return;        // scan once per millisecond
  lastScan = now;

  scanKeys(now);
  updateDial(now);

  // Only talk to Windows when something changed. If a send fails (for example
  // while the PC is asleep) it stays pending and is tried again.
  for (uint8_t c = 0; c < CONTROLLERS; c++) {
    if (bitRead(pending, c) && usb.send(c, reports[c])) bitClear(pending, c);
  }
}
