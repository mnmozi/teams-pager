package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	msgraphsdk "github.com/microsoftgraph/msgraph-sdk-go"
	graphmodels "github.com/microsoftgraph/msgraph-sdk-go/models"
)

func main() {
	color := flag.String("color", "0076D7", "Specify the color.")
	summary := flag.String("summary", "Alert", "Specify the summary.")
	title := flag.String("title", "Notification", "Specify the title.")
	subtitle := flag.String("subtitle", "Today", "Specify the subtitle.")
	text := flag.String("text", "This is a sample text message 📝", "Specify the text.")
	urlParam := flag.String("url", "", "Specify a URL for a button.")
	urlName := flag.String("urlname", "Go to URL", "Specify the name of the URL button.")
	usernames := flag.String("username", "", "Specify the name of the User and split them with (,).")
	userIDs := flag.String("userid", "", "Specify the ID of the Users and split them with (,).")
	c := flag.Bool("c", false, "set it to call the user (you need to set username and userd).")
	// Parse the flags
	flag.Parse()

	// Check if the -c flag is passed
	if *c {
		if *usernames == "" || *userIDs == "" {
			log.Fatal("When using the -c flag, you must provide both userName and userID.")
		}
	}
	err := checkEnvVars("TEAMS_WEBHOOK")
	if err != nil {
		log.Fatalf("Error: %v", err)
	}
	webhook := os.Getenv("TEAMS_WEBHOOK")
	sendMsg(color, summary, title, subtitle, text, urlParam, urlName, &webhook)

	if *c {
		err = checkEnvVars("TENANT_ID", "CLIENT_ID", "CLIENT_SECRET")
		if err != nil {
			log.Fatalf("Error: %v", err)
		}
		tenantID := os.Getenv("TENANT_ID")
		clientID := os.Getenv("CLIENT_ID")
		clientSecret := os.Getenv("CLIENT_SECRET")
		rawScope := os.Getenv("SCOPE")
		scope := []string{}
		if len(rawScope) != 0 {
			scope = strings.Split(rawScope, ",")
		}
		graphClient, err := getGraphClient(tenantID, clientID, clientSecret, scope)
		if err != nil {
			log.Fatalf("Error: %v", err)
		}
		usernamesArray := strings.Split(*usernames, ",")
		userIDsArray := strings.Split(*userIDs, ",")
		if len(usernamesArray) != len(userIDsArray) {
			log.Fatalf("You the length of the usernames and userIDs not the same.")
		}
		for i := 0; i < len(usernamesArray); i++ {
			err = call(graphClient, usernamesArray[i], userIDsArray[i], tenantID)
			if err != nil {
				log.Fatalf("Error: %v", err)
			}
		}
	}

}

// This function will take a graph client and teamID, channelID and will send the content to this channel
// graphClient: this is the pointer to the GraphServiceClient, you can get this with the getGraphClient function
// teamID: this is the team ID in teams, you can get it using the steps in this link https://support.powell-software.com/hc/en-us/articles/10212114162578-TIPS-How-to-find-a-team-id-and-a-channel-id-in-Microsoft-Teams#team-id-0-2
// channelID: this is the channel ID in the team you created in teams you can also follow this link to find it https://support.powell-software.com/hc/en-us/articles/10212114162578-TIPS-How-to-find-a-team-id-and-a-channel-id-in-Microsoft-Teams#team-id-0-2
// content: this is the message you will send to the group
func sendMsg(color, summary, title, subtitle, text, urlParam, urlName, webhookURL *string) {
	// Construct the message payload
	message := map[string]interface{}{
		"@type":      "MessageCard",
		"@context":   "http://schema.org/extensions",
		"themeColor": *color,
		"summary":    *summary,
		"sections": []map[string]interface{}{
			{
				"activityTitle":    *title,
				"activitySubtitle": *subtitle,
				"text":             *text,
			},
		},
	}

	// If url parameter is provided, add a button to the message
	if *urlParam != "" {
		message["potentialAction"] = []map[string]interface{}{
			{
				"@type": "OpenUri",
				"name":  *urlName,
				"targets": []map[string]interface{}{
					{
						"os":  "default",
						"uri": *urlParam,
					},
				},
			},
		}
	}

	messageJSON, err := json.Marshal(message)
	if err != nil {
		panic(err)
	}

	_, err = http.Post(*webhookURL, "application/json", bytes.NewBuffer(messageJSON))
	if err != nil {
		panic(err)
	}
}

// This function will take a graph api client and make a call to a user
// graphClient: this is the pointer to the GraphServiceClient, you can get this with the getGraphClient function
// displayName: this is the user's display name, you can find the user's display name by asking the user to visit this url https://developer.microsoft.com/en-us/graph/graph-explorer and run a get request to https://graph.microsoft.com/v1.0/me
// id: this is the user's ID, you can also get it using the previous step
// tenantID: this is the tenant ID of the user
func call(graphClient *msgraphsdk.GraphServiceClient, displayName, id, tenantID string) error {
	requestBody := graphmodels.NewCall()
	callbackUri := ""
	requestBody.SetCallbackUri(&callbackUri)

	invitationParticipantInfo := graphmodels.NewInvitationParticipantInfo()
	identity := graphmodels.NewIdentitySet()
	user := graphmodels.NewIdentity()
	user.SetDisplayName(&displayName)
	user.SetId(&id)
	identity.SetUser(user)
	invitationParticipantInfo.SetIdentity(identity)

	targets := []graphmodels.InvitationParticipantInfoable{
		invitationParticipantInfo,
	}
	requestBody.SetTargets(targets)
	requestBody.SetTenantId(&tenantID)
	modality := graphmodels.AUDIO_MODALITY
	requestedModalities := []graphmodels.Modality{
		modality,
	}
	requestBody.SetRequestedModalities(requestedModalities)
	callOptions := graphmodels.NewOutgoingCallOptions()
	isContentSharingNotificationEnabled := true
	callOptions.SetIsContentSharingNotificationEnabled(&isContentSharingNotificationEnabled)
	requestBody.SetCallOptions(callOptions)
	mediaConfig := graphmodels.NewServiceHostedMediaConfig()
	requestBody.SetMediaConfig(mediaConfig)

	_, err := graphClient.Communications().Calls().Post(context.Background(), requestBody, nil)
	if err != nil {
		log.Printf("%+v", err)
		return fmt.Errorf("Error creating the call: %v\n", err)
	}
	log.Println("call was initiated successfully")
	return nil

}

func getGraphClient(tenantID, clientID, clientSecret string, scope []string) (*msgraphsdk.GraphServiceClient, error) {
	defaultScope := []string{"https://graph.microsoft.com/.default"}
	if len(scope) == 0 {
		scope = defaultScope
	}

	clientCredentialConfig, err := azidentity.NewClientSecretCredential(tenantID, clientID, clientSecret, nil)
	if err != nil {
		return nil, fmt.Errorf("Error creating credentials: %v\n", err)
	}
	log.Println("client credentials retrieved successfully")
	graphClient, err := msgraphsdk.NewGraphServiceClientWithCredentials(clientCredentialConfig, scope)

	if err != nil {
		return nil, fmt.Errorf("Error creating the graph Client: %v\n", err)
	}
	log.Println("graph client was created successfully")
	return graphClient, nil
}

func checkEnvVars(vars ...string) error {
	for _, v := range vars {
		if os.Getenv(v) == "" {
			return fmt.Errorf("Environment variable %s is not set", v)
		}
	}
	return nil
}
