/*
 * ESP32 Door Opener
 * - Опрашивает API /check
 * - При open: true включает реле и ставит флаг doorOpenRequested
 * - Проверяет датчик двери: была ли дверь реально открыта
 * - После открытия сбрасывает флаг (API не опрашивается пока флаг активен)
 */

#include <WiFi.h>
#include <HTTPClient.h>

// === Настройки Wi-Fi ===
const char* ssid     = "muza 2.4";
const char* password = "s1h4sr39@nlwg43wd";

// === Настройки сервера ===
const char* serverUrl = "http://212.67.8.211:8781/check?token=fvrbeuifhe3gf73esdd";

// === Пин реле и датчика двери ===
const int relayPin       = 5;   // GPIO5 → SIGN реле (active LOW)
const int doorSensorPin  = 4;   // пин датчика двери (HIGH = открыта, LOW = закрыта)

// === Тайминги ===
const unsigned long impulseTime   = 1000;   // 1 сек импульс реле
const unsigned long checkInterval = 5000;   // опрос API каждые 5 сек
const unsigned long doorTimeout   = 15000;  // ждём открытия макс 15 сек

// === Состояние ===
bool doorOpenRequested = false;   // флаг: команда получена, ждём открытия
unsigned long relayStartTime = 0;
bool relayActive = false;
unsigned long lastCheck = 0;

void setup() {
  Serial.begin(115200);
  delay(100);
  Serial.println("\n=== ESP32 Door Opener started ===");

  pinMode(relayPin, OUTPUT);
  digitalWrite(relayPin, HIGH);  // выключено (active LOW)
  pinMode(doorSensorPin, INPUT_PULLUP);

  WiFi.mode(WIFI_STA);
  WiFi.begin(ssid, password);
  Serial.print("Connecting to WiFi...");

  int attempts = 0;
  while (WiFi.status() != WL_CONNECTED && attempts < 30) {
    delay(500);
    Serial.print(".");
    attempts++;
  }

  if (WiFi.status() == WL_CONNECTED) {
    Serial.println("\nWiFi connected!");
    Serial.print("IP address: ");
    Serial.println(WiFi.localIP());
  } else {
    Serial.println("\nFailed to connect to WiFi!");
  }
}

// HIGH = дверь открыта, LOW = закрыта (поменяй на LOW если полярность другая)
bool isDoorOpen() {
  return digitalRead(doorSensorPin) == HIGH;
}

void loop() {
  unsigned long now = millis();

  // Обработка импульса реле (non-blocking)
  if (relayActive && (now - relayStartTime >= impulseTime)) {
    digitalWrite(relayPin, HIGH);
    relayActive = false;
    Serial.println("Реле выключено после импульса");
  }

  if (doorOpenRequested) {
    // Флаг активен — не опрашиваем API, ждём открытия двери
    if (isDoorOpen()) {
      doorOpenRequested = false;
      Serial.println("Дверь открыта, флаг сброшен");
    } else if (now - relayStartTime > doorTimeout) {
      doorOpenRequested = false;
      Serial.println("Таймаут: дверь не открылась");
    }
  } else {
    // Обычный режим — опрашиваем API
    if (millis() - lastCheck >= checkInterval) {
      lastCheck = millis();

      if (WiFi.status() == WL_CONNECTED) {
        HTTPClient http;
        http.setTimeout(8000);
        http.begin(serverUrl);

        int httpCode = http.GET();

        if (httpCode > 0) {
          String payload = http.getString();
          Serial.print("HTTP ");
          Serial.print(httpCode);
          Serial.print(" | ");
          Serial.println(payload);

          if (payload.indexOf("\"open\":true") != -1) {
            if (!relayActive) {
              Serial.println("Сервер разрешил открыть дверь!");
              doorOpenRequested = true;
              digitalWrite(relayPin, LOW);
              relayStartTime = millis();
              relayActive = true;
            }
          }
        } else {
          Serial.printf("Ошибка HTTP: %s\n", http.errorToString(httpCode).c_str());
        }
        http.end();
      } else {
        Serial.println("WiFi отвалился — переподключаюсь...");
        WiFi.reconnect();
        delay(2000);
      }
    }
  }
}
