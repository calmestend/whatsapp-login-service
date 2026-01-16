package main

import (
	"fmt"
	"net/http"
	"github.com/charmbracelet/log"
)

const port int32 = 8080

const indexHTML = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>WhatsApp Embedded Signup</title>
</head>
<body>
  <div id="fb-root"></div>
  <button onclick="launchWhatsAppSignup()" style="background-color: #1877f2; border: 0; border-radius: 4px; color: #fff; cursor: pointer; font-family: Helvetica, Arial, sans-serif; font-size: 16px; font-weight: bold; height: 40px; padding: 0 24px;">Login with Facebook</button>
  <p>Session info response:</p>
  <pre id="session-info-response"></pre>
  <br>
  <p>SDK response:</p>
  <pre id="sdk-response"></pre>

  <script>
    window.addEventListener('message', (event) => {
      if (event.origin !== "https://www.facebook.com" && event.origin !== "https://web.facebook.com") {
        return;
      }
      try {
        const data = JSON.parse(event.data);
        if (data.type === 'WA_EMBEDDED_SIGNUP') {
          if (data.event === 'FINISH') {
            const {phone_number_id, waba_id} = data.data;
            console.log("Phone number ID ", phone_number_id, " WhatsApp business account ID ", waba_id);
          } else if (data.event === 'CANCEL') {
            const {current_step} = data.data;
            console.warn("Cancel at ", current_step);
          } else if (data.event === 'ERROR') {
            const {error_message} = data.data;
            console.error("error ", error_message);
          }
        }
        document.getElementById("session-info-response").textContent = JSON.stringify(data, null, 2);
      } catch {
        console.log('Non JSON Responses', event.data);
      }
    });
  </script>

  <script>
    const fbLoginCallback = (response) => {
      if (response.authResponse) {
        const code = response.authResponse.code;
        // TODO: Send code to your backend
        console.log("Auth code:", code);
      }
      document.getElementById("sdk-response").textContent = JSON.stringify(response, null, 2);
    }

    const launchWhatsAppSignup = () => {
      FB.login(fbLoginCallback, {
        config_id: '1482981399558000',
        response_type: 'code',
        override_default_response_type: true,
        extras: {"version":"v3"}
      });
    }
  </script>

  <script>
    window.fbAsyncInit = function() {
      FB.init({
        appId            : '1260594759179359',
        autoLogAppEvents : true,
        xfbml            : true,
        version          : 'v21.0'
      });
    };
  </script>

  <script async defer crossorigin="anonymous"
    src="https://connect.facebook.net/en_US/sdk.js">
  </script>
</body>
</html>`

func main() {
	log.Info("Starting service", "port", port)

	http.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, indexHTML)
	})

	http.HandleFunc("POST /auth/callback", func(w http.ResponseWriter, r *http.Request) {
		code := r.FormValue("code")
		log.Info("Received auth code", "code", code)
		
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"status": "success"}`)
	})

	if err := http.ListenAndServe(fmt.Sprintf(":%d", port), nil); err != nil {
		log.Fatal("Server failed to start", "error", err)
	}
}
