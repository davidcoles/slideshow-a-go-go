package main

import (
	"embed"
	"encoding/json"
	"flag"
	"io/fs"
	"log"
	"math/rand"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

//go:embed assets
var ASSETS embed.FS

type Item struct {
	Asset    int64  `json:"asset"`              // arbitrary number to identify individual pieces of content
	Type     string `json:"type"`               // "mp4", "jpg", "png", or "www" for web pages
	URL      string `json:"url"`                // where to load the content from
	Fade     int    `json:"fade,omitempty"`     // a negative value fades in before the current item has finished
	Duration uint   `json:"duration,omitempty"` // set to 0 for videos to play for their natural length
	Rotation int    `json:"rotation,omitempty"` // can be used to rotate web pages for portrait orientation (eg.: -90)
}

type Loop struct {
	Loop []Item `json:"loop,omitempty"`
}

type Play struct {
	Play Item `json:"play"`
}

var play = make(chan string)

func handleWebSocket(w http.ResponseWriter, r *http.Request) {

	done := make(chan bool)
	defer close(done)

	var upgrader = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}

	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("upgrade: %v", err)
		return
	}
	defer conn.Close()

	go func() {
		for {
			select {
			case s := <-play:
				msg, _ := json.Marshal(Play{Play: onDemand(s)})
				if err := conn.WriteMessage(websocket.TextMessage, []byte(msg)); err != nil {
					log.Println("write:", err)
				} else {
					log.Println("sent play", string(msg))
				}

			case <-done:
				return
			}

		}
	}()

	go func() {

		msg := []byte(`{"rotation": 0}`)

		if *rotate {
			msg = []byte(`{"rotation": 180}`)
		}

		// set to 180 if, for example, a portrait screen has been mounted wrongly
		if err := conn.WriteMessage(websocket.TextMessage, msg); err != nil {
			log.Println("write:", err)
		} else {
			log.Println("sent rotation")
		}

		// every two minutes send a randomly ordered loop of items to play
		ticker := time.NewTicker(time.Minute * 2)
		defer ticker.Stop()

		for n := 0; ; n++ {

			loop := prepareLoop(n)
			msg, _ = json.Marshal(Loop{Loop: loop})

			if err := conn.WriteMessage(websocket.TextMessage, msg); err != nil {
				log.Println("write:", err)
			} else {
				log.Println("sent loop", string(msg))
			}

			select {
			case <-done:
				return
			case <-ticker.C:
			}
		}
	}()

	for {
		messageType, message, err := conn.ReadMessage()
		if err != nil {
			if !websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
				log.Printf("read: %v", err)
			}
			return
		}

		if messageType == websocket.TextMessage {
			log.Printf("message: %s", message)
		} else {
			log.Printf("binary message: %x", message)
		}
	}
}

func prepareLoop(n int) []Item {

	var r int

	if *portrait {
		r = -90
	}

	loop := []Item{
		Item{17648520, "mp4", "17648520_1920_1080_25fps.mp4", -500, 0, 0},
		Item{3805776, "mp4", "3805776-hd_1920_1080_25fps.mp4", -500, 0, 0},
		Item{4615691, "mp4", "4615691-hd_1920_1080_25fps.mp4", -500, 0, 0},
		Item{5657109, "mp4", "5657109-hd_1920_1080_25fps.mp4", -500, 0, 0},
		Item{5087348, "mp4", "5087348-hd_1920_1080_25fps.mp4", -500, 0, 0},
		Item{374054, "jpg", "pexels-burst-374054.jpg", -1000, 5000, 0},
		Item{207489, "jpg", "pexels-pixabay-207489.jpg", -1000, 5000, 0},
		Item{210588, "jpg", "pexels-pixabay-210588.jpg", -1000, 5000, 0},
		Item{256380, "jpg", "pexels-pixabay-256380.jpg", -1000, 5000, 0},
		Item{270348, "jpg", "pexels-pixabay-270348.jpg", -1000, 5000, 0},
		Item{123456, "www", "123456.html", -1000, 5000, r},
	}

	rand.Shuffle(len(loop), func(i, j int) { loop[i], loop[j] = loop[j], loop[i] })

	return loop
}

func onDemand(s string) Item {

	var r int

	if *portrait {
		r = -90
	}

	var asset int64 = 123456
	url := "123456.html"

	// some funky WebGL pages - override the asset number below if desired
	switch s {
	case "weather":
		url = "123456.html"
	case "pasta":
		url = "https://alteredqualia.com/three/examples/webgl_pasta.html"
	case "ultrawater":
		url = "https://gelatin.games/ultrawater"
	case "tokyo":
		url = "https://jeantimex.github.io/tokyo/"
	case "clearwater":
		url = "https://aureliengmz.github.io/clearwater/"
	case "paper":
		url = "https://tympanus.net/Demos/PaperCrumble/"
	case "teapot":
		url = "https://codepen.io/VoXelo/full/YPyQVNm"
	case "vortex":
		url = "https://apps.amandaghassaei.com/VortexShedding/"
	case "rain":
		url = "https://tympanus.net/Development/RainEffect/"
	case "waves":
		url = "https://david.li/waves/"
	case "water":
		url = "https://oimo.io/works/water/"
	case "clock":
		url = "https://oimo.io/works/clock/"
	case "kinetic":
		url = "https://tympanus.net/Tutorials/codrops-kinetic-typo/"
	case "marbles":
		url = "https://tympanus.net/Tutorials/MagicalMarbles/"
	case "hole":
		url = "https://codepen.io/strangerintheq/full/bGeRqpz"
	case "control":
		url = "https://codepen.io/shubniggurath/full/GRqbBMm"
	case "showroom":
		url = "https://jeantimex.github.io/showroom/"
	case "neon":
		url = "https://jeantimex.github.io/neon/"
	}

	return Item{asset, "www", url, -1000, 60000, r}
}

var rotate = flag.Bool("rotate", false, "rotate the screen 180 degrees")
var portrait = flag.Bool("portrait", false, "rotate webpages -90 degrees for portrait display of content")

func main() {

	flag.Parse()

	assets, _ := fs.Sub(ASSETS, "assets")

	http.HandleFunc("/", http.FileServer(http.FS(assets)).ServeHTTP)
	http.HandleFunc("/ws", handleWebSocket)

	http.HandleFunc("/od/{name...}", func(w http.ResponseWriter, r *http.Request) {
		select {
		case play <- r.PathValue("name"):
		default:
		}
	})

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
