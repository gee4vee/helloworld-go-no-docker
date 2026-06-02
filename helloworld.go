package main

// Universal Hello World Go Application
// This application can run in multiple contexts:
// - IBM Cloud Code Engine (Apps, Jobs, Fleets)
// - Virtual Server Instances (VSI)
// - Local development environments
// - Docker containers
// - Kubernetes clusters
//
// It automatically detects the runtime environment and adapts accordingly.

import (
	"context"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	SLEEP_MIN int = 10
	SLEEP_MAX int = 30
)

func Curl(url string) (string, error) {
	cmd := exec.Command("curl", "--http0.9", "-s", url)
	res, err := cmd.CombinedOutput()
	return string(res), err
}

const bucketDir = "/mnt/bucket"
const bucketServePath = "/bucket"

var GlobalDebug = (os.Getenv("DEBUG") != "")
var envs = []string{}
var msg = ""
var skips = []string{
	"KUBERNETES_",
	"K_CONFIG",
	"K_SERVICE",
}

func Debug(doit bool, format string, args ...interface{}) {
	// If either is 'true' then print it
	if !GlobalDebug && !doit {
		return
	}

	format = time.Now().Format("2006-01-02 15:04:05 ") + format + "\n"
	fmt.Fprintf(os.Stderr, format, args...)
}

// Detect the runtime environment
func DetectEnvironment() string {
	if os.Getenv("CE_APP") != "" || os.Getenv("CE_JOB") != "" {
		return "Code Engine"
	}
	if os.Getenv("KUBERNETES_SERVICE_HOST") != "" {
		return "Kubernetes"
	}
	if _, err := os.Stat("/.dockerenv"); err == nil {
		return "Docker"
	}
	if os.Getenv("HOSTNAME") != "" {
		return "VSI/Server"
	}
	return "Local"
}

// Get the application name from environment or default
func GetAppName() string {
	if name := os.Getenv("CE_APP"); name != "" {
		return name
	}
	if name := os.Getenv("APP_NAME"); name != "" {
		return name
	}
	if hostname, err := os.Hostname(); err == nil {
		return hostname
	}
	return "helloworld-app"
}

// Get the revision/version from environment or default
func GetRevision() string {
	if rev := os.Getenv("K_REVISION"); rev != "" {
		return rev
	}
	if rev := os.Getenv("APP_VERSION"); rev != "" {
		return rev
	}
	return "v1.0.0"
}

// Get environment-specific message and ASCII art
func GetEnvironmentMessage(env string) (string, string) {
	switch env {
	case "Code Engine":
		return `
   ____          _        _____             _
  / ___|___   __| | ___  | ____|_ __   __ _(_)_ __   ___
 | |   / _ \ / _' |/ _ \ |  _| | '_ \ / _' | | '_ \ / _ \
 | |__| (_) | (_| |  __/ | |___| | | | (_| | | | | |  __/
  \____\___/ \__,_|\___| |_____|_| |_|\__, |_|_| |_|\___|
                                      |___/              `,
			"🚀 Running on IBM Cloud Code Engine - Serverless at its finest!"

	case "Kubernetes":
		return `
  _  __     _                          _
 | |/ /   _| |__   ___ _ __ _ __   ___| |_ ___  ___
 | ' / | | | '_ \ / _ \ '__| '_ \ / _ \ __/ _ \/ __|
 | . \ |_| | |_) |  __/ |  | | | |  __/ ||  __/\__ \
 |_|\_\__,_|_.__/ \___|_|  |_| |_|\___|\__\___||___/`,
			"☸️  Running on Kubernetes - Orchestrated and scalable!"

	case "Docker":
		return `
  ____             _
 |  _ \  ___   ___| | _____ _ __
 | | | |/ _ \ / __| |/ / _ \ '__|
 | |_| | (_) | (__|   <  __/ |
 |____/ \___/ \___|_|\_\___|_|   `,
			"🐳 Running in Docker - Containerized and portable!"

	case "VSI/Server":
		return `
 __     _______ ___
 \ \   / / ____|_ _|
  \ \ / /|  _|  | |
   \ V / | |___ | |
    \_/  |_____|___|`,
			"🖥️  Running on Virtual Server Instance - Reliable and dedicated!"

	case "Local":
		return `
  _                     _
 | |    ___   ___ __ _| |
 | |   / _ \ / __/ _' | |
 | |__| (_) | (_| (_| | |
 |_____\___/ \___\__,_|_|`,
			"💻 Running locally - Development mode!"

	default:
		return `
  _   _      _ _        __        __         _     _
 | | | | ___| | | ___   \ \      / /__  _ __| | __| |
 | |_| |/ _ \ | |/ _ \   \ \ /\ / / _ \| '__| |/ _' |
 |  _  |  __/ | | (_) |   \ V  V / (_) | |  | | (_| |
 |_| |_|\___|_|_|\___/     \_/\_/ \___/|_|  |_|\__,_|`,
			"🌍 Running in unknown environment - Universal deployment!"
	}
}

// Print an cool message to the Writer that's passed in
func PrintMessage(w io.Writer, showAll bool) {
	env := DetectEnvironment()
	appName := GetAppName()
	revision := GetRevision()

	asciiArt, envMessage := GetEnvironmentMessage(env)

	fmt.Fprintf(w, "%s:\n", msg)
	fmt.Fprintln(w, asciiArt)
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, envMessage)
	fmt.Fprintln(w, "")
	fmt.Fprintf(w, "Environment: %s\n", env)
	fmt.Fprintf(w, "Application: %s\n", appName)
	fmt.Fprintf(w, "Revision: %s\n", revision)
	fmt.Fprintln(w, "")

	fmt.Fprintf(w, "Some Env Vars:\n")
	fmt.Fprintf(w, "--------------\n")
	for _, env := range envs {
		if !showAll {
			skipIt := false
			for _, skip := range skips {
				if strings.HasPrefix(env, skip) {
					skipIt = true
					break
				}
			}
			if skipIt {
				continue
			}
		}
		fmt.Fprintf(w, "%s\n", env)
	}

	if IsBucketMounted() {
		fmt.Fprintf(w, "--------------\n")
		fmt.Fprintf(w, "\n")
		fmt.Fprintf(w, "Detected a mounted storage bucket under '%s'.\n", bucketDir)
		fmt.Fprintf(w, "Feel free to explore!\n")
		if !IsJob() {
			fmt.Fprintf(w, "Access at: %s%s\n", GetBaseURL(), bucketServePath)
		}
	}
}

// This func will handle all incoming HTTP requests
func HandleHTTP(w http.ResponseWriter, r *http.Request) {
	body := []byte{}
	debug := false
	showAll := (os.Getenv("SHOW") != "")

	// If there's a body then read it in for later use
	if r.Body != nil {
		body, _ = io.ReadAll(r.Body)
	}

	// Turn on debugging if the 'debug' query param is there. Just for
	// this request tho - unless global debug is set.
	if _, ok := r.URL.Query()["debug"]; ok {
		debug = true
	}

	// Allow for people to enable 'showAll' on a per request basis
	if _, ok := r.URL.Query()["show"]; ok {
		showAll = true
	}

	// render a log statement on each HTTP call
	fmt.Printf("Hello from helloworld! I'm a HTTP request served by '%s' revision '%s'\n\n", 
		GetAppName(), GetRevision())
	PrintMessage(os.Stdout, showAll)

	Debug(debug, "%s:\n%s %s\nHeaders:\n%s\n\nBody:\n%s\n",
		time.Now().String(), r.Method, r.URL, r.Header, string(body))

	// If the 'sleep' query parameter is passed in then sleep for
	// that many seconds
	if t := r.URL.Query().Get("sleep"); t != "" {
		len, _ := strconv.Atoi(t)
		Debug(debug, "Sleeping %d", len)
		time.Sleep(time.Duration(len) * time.Second)
	}

	// If the 'crash' query parameter is passed in then crash!
	if r.URL.Query().Get("crash") != "" {
		Debug(debug, "Crashing...")
		os.Exit(1)
	}

	// If 'fail' query parameter is there then return its value
	// as the HTTP return code, defaults to '500'
	if t, ok := r.URL.Query()["fail"]; ok {
		status := 500

		if t != nil && t[0] != "" {
			status, _ = strconv.Atoi(t[0])
		}
		Debug(debug, "Failing with: %d", status)
		w.WriteHeader(status)
	}

	// If there's no 'body' then just print something neat.
	// But if there is a body, echo it back to the client.
	if len(body) == 0 {
		w.Header().Add("Content-Type", "text/plain")
		PrintMessage(w, showAll)
	} else {
		fmt.Fprintf(w, string(body)+"\n")
	}
}

func IsJob() bool {
	// If we're being run as a Batch Job then the JOB_INDEX env var will be set.
	return os.Getenv("JOB_INDEX") != ""
}

func IsFleet() bool {
	// If we're being run as a Fleet then the CE_TASK_INDEX or CE_TASK_ID env var will be set.
	return os.Getenv("CE_TASK_INDEX") != "" || os.Getenv("CE_TASK_ID") != ""
}

func GetBaseURL() string {
	// Try Code Engine URL format first
	if os.Getenv("CE_APP") != "" && os.Getenv("CE_SUBDOMAIN") != "" && os.Getenv("CE_DOMAIN") != "" {
		return fmt.Sprintf("https://%s.%s.%s", os.Getenv("CE_APP"), os.Getenv("CE_SUBDOMAIN"), os.Getenv("CE_DOMAIN"))
	}
	
	// Try custom BASE_URL
	if baseURL := os.Getenv("BASE_URL"); baseURL != "" {
		return baseURL
	}
	
	// Default to localhost with configured port
	port := GetPort()
	return fmt.Sprintf("http://localhost:%s", port)
}

func GetPort() string {
	// Check for PORT environment variable (common in cloud platforms)
	if port := os.Getenv("PORT"); port != "" {
		return port
	}
	// Default to 8080
	return "8080"
}

func IsBucketMounted() bool {
	info, err := os.Stat(bucketDir)
	return err == nil && info.IsDir()
}

func ShouldCrash() bool {
	// If the 'CRASH' or 'FAIL' env vars are set then crash!
	if os.Getenv("CRASH") != "" || os.Getenv("FAIL") != "" {
		return true
	}

	// If the env var SUCCESS_RATE is set, the decision to succeed or fail is being calculated randomly
	if os.Getenv("SUCCESS_RATE") != "" {
		successRate, err := strconv.ParseFloat(os.Getenv("SUCCESS_RATE"), 64)
		if err != nil || successRate > 1 || successRate < 0 {
			// non-parsable values lead to a 50% success rate
			successRate = 0.5
		}

		// Check whether the successRate is higher than a randomly generated number between 0 and 1
		random := rand.Float64()
		if successRate > random {
			return false
		}

		return true
	}
	return false
}

func NewBucketRouter() http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/", BucketLandingPageHandler)
	mux.HandleFunc("/upload", FileUploadHandler)

	fileServer := http.FileServer(http.Dir(bucketDir))
	mux.Handle("/files/", http.StripPrefix("/files/", fileServer))

	return http.StripPrefix(bucketServePath, mux)
}

func BucketLandingPageHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `
        <h2>Bucket Explorer</h2>
        <p>Use this form to upload files to the bucket mounted at '%s'.</p>
        <form action="%s/upload" method="post" enctype="multipart/form-data">
            <input type="file" name="file" id="file">
            <input type="submit" value="Upload File">
        </form>
        <br>
        <h3><a href="%s/files/">Browse Uploaded Files</a></h3>
    `, bucketDir, bucketServePath, bucketServePath)
}

func FileUploadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	file, handler, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Error retrieving the file", http.StatusBadRequest)
		return
	}
	defer file.Close()

	dstPath := filepath.Join(bucketDir, handler.Filename)
	dst, err := os.Create(dstPath)
	if err != nil {
		http.Error(w, "Unable to create the file for writing", http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		http.Error(w, "Unable to copy file content", http.StatusInternalServerError)
		return
	}

	Debug(false, "Successfully uploaded file: %s", handler.Filename)
	http.Redirect(w, r, bucketServePath, http.StatusSeeOther)
}

func main() {
	ctx := context.Background()
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)

	// Just for fun
	if os.Getenv("SHOW") == "" {
		os.Setenv("z", "Set env var 'SHOW' to see all variables")
	}

	// Figure out what message we want to print. You can override this
	// via the "MSG" environment variable. Or, you can just change who
	// it says hello to via the "TARGET" environment variable
	msg = os.Getenv("MSG")
	if msg == "" {
		target := os.Getenv("TARGET")
		if target == "" {
			target = "World"
		}
		msg = "Hello " + target + " from"
	}

	// Get the list of env vars, and sort them for easy reading
	envs = os.Environ()
	sort.StringSlice(envs).Sort()
	Debug(false, "Envs:\n%s", strings.Join(envs, "\n"))

	// Detect and log the runtime environment
	environment := DetectEnvironment()
	Debug(false, "Detected runtime environment: %s", environment)

	// Real work.
	// If run as part of a Batch Job or Fleet it just prints the message to stdout.
	// Otherwise run as part of an App and start the HTTP server to process incoming requests
	if IsFleet() {
		// Fleet tasks run to completion
		fleetName := os.Getenv("CE_FLEET_NAME")
		if fleetName == "" {
			fleetName = "unknown-fleet"
		}

		sleep := os.Getenv("SLEEP")
		sleepDuration := 0
		if sleep == "RANDOM" {
			sleepDuration = rand.IntN(SLEEP_MAX-SLEEP_MIN) + SLEEP_MIN
		} else {
			sleepDuration, _ = strconv.Atoi(sleep)
		}

		// Check whether the job should sleep a while before printing the helloworld statement
		if sleepDuration > 0 {
			Debug(false, "Sleeping %ds", sleepDuration)
			time.Sleep(time.Duration(sleepDuration) * time.Second)
		}

		fmt.Printf("Hello from helloworld! I'm a task of fleet: %s! Task Index: %s, Task ID: %s\n\n", 
			fleetName, os.Getenv("CE_TASK_INDEX"), os.Getenv("CE_TASK_ID"))
		PrintMessage(os.Stdout, os.Getenv("SHOW") != "")

		// If the 'CRASH' or 'FAIL' env vars are set then crash!
		if ShouldCrash() {
			fmt.Printf("Crashing...\n")
			os.Exit(1)
		}

	} else if IsJob() {
		// Jobs can be either started in 'task' mode and run to completion or in 'daemon' mode
		jobMode := os.Getenv("JOB_MODE")
		if jobMode == "" {
			jobMode = "task"
		}

		// Start an endless for loop for daemon mode
		for {
			sleep := os.Getenv("SLEEP")
			sleepDuration := 0
			if sleep == "RANDOM" {
				sleepDuration = rand.IntN(SLEEP_MAX-SLEEP_MIN) + SLEEP_MIN
			} else if sleep != "" {
				sleepDuration, _ = strconv.Atoi(sleep)
			} else if sleep == "" && jobMode == "daemon" {
				// Sleep for 60 seconds and then re-do the execution
				sleepDuration = 60
			}

			// Check whether the job should sleep a while before printing the helloworld statement
			if sleepDuration > 0 {
				Debug(false, "Sleeping %ds", sleepDuration)
				time.Sleep(time.Duration(sleepDuration) * time.Second)
			}

			jobIndex := os.Getenv("JOB_INDEX")
			jobArraySize := os.Getenv("JOB_ARRAY_SIZE")
			if jobIndex == "" {
				jobIndex = "0"
			}
			if jobArraySize == "" {
				jobArraySize = "1"
			}

			fmt.Printf("Hello from helloworld! I'm a %s job! Index: %s of %s\n\n", jobMode, jobIndex, jobArraySize)
			PrintMessage(os.Stdout, os.Getenv("SHOW") != "")

			// If the 'CRASH' or 'FAIL' env vars are set then crash!
			if ShouldCrash() {
				fmt.Printf("Crashing...\n")
				os.Exit(1)
			}

			if jobMode == "task" {
				// If this job is of type task (aka run-to-completion), let it exit the loop
				break
			}
		}
	} else {
		// HTTP Server mode - works in any environment
		port := GetPort()
		srv := &http.Server{Addr: ":" + port}

		// Register the http handler for all requests
		http.HandleFunc("/", HandleHTTP)

		// Add health check endpoint
		http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"status":"healthy","app":"%s","revision":"%s","environment":"%s"}`, 
				GetAppName(), GetRevision(), DetectEnvironment())
		})

		// Add readiness check endpoint
		http.HandleFunc("/ready", func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"status":"ready"}`)
		})

		if IsBucketMounted() {
			http.Handle(bucketServePath+"/", NewBucketRouter())
		}

		// HTTP_DELAY will pause for 'delay' seconds before starting the
		// HTTP server. This is useful for simulating a long readiness probe
		if delay := os.Getenv("HTTP_DELAY"); delay != "" {
			if sec, _ := strconv.Atoi(delay); sec != 0 {
				Debug(false, "Sleeping %d seconds before starting server", sec)
				time.Sleep(time.Duration(sec) * time.Second)
			}
		}

		go func() {
			env := DetectEnvironment()
			asciiArt, envMessage := GetEnvironmentMessage(env)
			
			// Print ASCII art line by line
			for _, line := range strings.Split(asciiArt, "\n") {
				if line != "" {
					Debug(true, line)
				}
			}
			Debug(true, "")
			Debug(true, envMessage)
			Debug(true, "")
			Debug(true, "Application '%s' has been started in %s environment", GetAppName(), env)
			Debug(true, "Listening on port %s", port)
			Debug(true, "Access the application at: %s", GetBaseURL())

			if err := srv.ListenAndServe(); err != http.ErrServerClosed {
				log.Fatalf("failed to start server: %v", err)
			}
		}()

		<-signals
		Debug(true, "shutting down server")
		if err := srv.Shutdown(ctx); err != nil {
			log.Fatalf("failed to shutdown server: %v", err)
		}
		Debug(true, "shutdown done")
	}
}

// Made with Bob
