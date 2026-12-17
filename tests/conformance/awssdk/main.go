// Conformité externe — SDK AWS Go v2 (cognitoidentityprovider)
//
// Seul l'endpoint change par rapport à un vrai compte AWS : le client SDK
// officiel parle à Gognito en local. Parcours complet, pool/client créés
// par le test (suffixe unique, rejouable) :
//
//	CreateUserPool -> CreateUserPoolClient (sans secret)
//	SignUp -> code de confirmation lu via GET /_dev/codes
//	       (exige COGNITO_LOCAL_DEV_CODES=on côté serveur)
//	ConfirmSignUp -> InitiateAuth USER_PASSWORD_AUTH -> GetUser
//	CreateGroup -> AdminAddUserToGroup -> AdminListGroupsForUser
//
// Variables : GOGNITO_ENDPOINT (défaut http://127.0.0.1:9229)
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"
)

func etape(format string, args ...any) {
	fmt.Printf("  ok - "+format+"\n", args...)
}

func fatal(contexte string, err error) {
	fmt.Fprintf(os.Stderr, "ÉCHEC %s : %v\n", contexte, err)
	os.Exit(1)
}

// codeConfirmation lit le dernier code local via l'endpoint dev de Gognito
// (équivalent local de l'email de confirmation AWS).
func codeConfirmation(endpoint, username string) (string, error) {
	for tentative := 0; tentative < 20; tentative++ {
		resp, err := http.Get(endpoint + "/_dev/codes?username=" + url.QueryEscape(username))
		if err != nil {
			return "", err
		}
		var corps struct {
			Codes []struct {
				Username string `json:"username"`
				Type     string `json:"type"`
				Code     string `json:"code"`
			} `json:"codes"`
		}
		err = json.NewDecoder(resp.Body).Decode(&corps)
		resp.Body.Close()
		if err != nil {
			return "", err
		}
		if resp.StatusCode != http.StatusOK {
			return "", fmt.Errorf("GET /_dev/codes -> HTTP %d (serveur lancé sans COGNITO_LOCAL_DEV_CODES=on ?)", resp.StatusCode)
		}
		for _, c := range corps.Codes {
			if c.Type == "confirmation" && c.Code != "" {
				return c.Code, nil
			}
		}
		time.Sleep(250 * time.Millisecond)
	}
	return "", fmt.Errorf("aucun code de confirmation pour %s via /_dev/codes", username)
}

func main() {
	endpoint := os.Getenv("GOGNITO_ENDPOINT")
	if endpoint == "" {
		endpoint = "http://127.0.0.1:9229"
	}
	ctx := context.Background()
	suffixe := fmt.Sprintf("%d", time.Now().UnixNano()%1_000_000_000)
	email := "sdk-go-" + suffixe + "@exemple.fr"
	motDePasse := "Conformite!2026"

	// Configuration SDK standard ; seul BaseEndpoint pointe sur Gognito.
	// Les credentials sont factices : Gognito accepte SigV4 sans le vérifier
	// (local uniquement, ADR-0009), le SDK signe quand même comme en prod.
	cfg := aws.Config{
		Region:      "eu-west-3",
		Credentials: credentials.NewStaticCredentialsProvider("AKIA-LOCAL-TEST", "secret-local-test", ""),
	}
	client := cognitoidentityprovider.NewFromConfig(cfg, func(o *cognitoidentityprovider.Options) {
		o.BaseEndpoint = aws.String(endpoint)
	})
	fmt.Printf("[awssdk] endpoint=%s user=%s\n", endpoint, email)

	pool, err := client.CreateUserPool(ctx, &cognitoidentityprovider.CreateUserPoolInput{
		PoolName: aws.String("conformance-sdk-go-" + suffixe),
		Policies: &types.UserPoolPolicyType{PasswordPolicy: &types.PasswordPolicyType{
			MinimumLength: aws.Int32(8), RequireUppercase: true,
			RequireLowercase: true, RequireNumbers: true,
		}},
		AutoVerifiedAttributes: []types.VerifiedAttributeType{types.VerifiedAttributeTypeEmail},
		UsernameAttributes:     []types.UsernameAttributeType{types.UsernameAttributeTypeEmail},
		MfaConfiguration:       types.UserPoolMfaTypeOptional,
	})
	if err != nil {
		fatal("CreateUserPool", err)
	}
	poolID := aws.ToString(pool.UserPool.Id)
	etape("CreateUserPool -> %s", poolID)

	appClient, err := client.CreateUserPoolClient(ctx, &cognitoidentityprovider.CreateUserPoolClientInput{
		UserPoolId:     aws.String(poolID),
		ClientName:     aws.String("conformance-sdk-go"),
		GenerateSecret: false,
		ExplicitAuthFlows: []types.ExplicitAuthFlowsType{
			types.ExplicitAuthFlowsTypeAllowUserPasswordAuth,
			types.ExplicitAuthFlowsTypeAllowRefreshTokenAuth,
			types.ExplicitAuthFlowsTypeAllowUserSrpAuth,
		},
	})
	if err != nil {
		fatal("CreateUserPoolClient", err)
	}
	clientID := aws.ToString(appClient.UserPoolClient.ClientId)
	etape("CreateUserPoolClient (sans secret) -> %s", clientID)

	signUp, err := client.SignUp(ctx, &cognitoidentityprovider.SignUpInput{
		ClientId: aws.String(clientID),
		Username: aws.String(email),
		Password: aws.String(motDePasse),
		UserAttributes: []types.AttributeType{
			{Name: aws.String("email"), Value: aws.String(email)},
		},
	})
	if err != nil {
		fatal("SignUp", err)
	}
	etape("SignUp -> UserSub=%s UserConfirmed=%v", aws.ToString(signUp.UserSub), signUp.UserConfirmed)

	code, err := codeConfirmation(endpoint, email)
	if err != nil {
		fatal("lecture du code de confirmation", err)
	}
	etape("code de confirmation lu via /_dev/codes (%d chiffres)", len(code))

	if _, err := client.ConfirmSignUp(ctx, &cognitoidentityprovider.ConfirmSignUpInput{
		ClientId:         aws.String(clientID),
		Username:         aws.String(email),
		ConfirmationCode: aws.String(code),
	}); err != nil {
		fatal("ConfirmSignUp", err)
	}
	etape("ConfirmSignUp accepté")

	auth, err := client.InitiateAuth(ctx, &cognitoidentityprovider.InitiateAuthInput{
		AuthFlow: types.AuthFlowTypeUserPasswordAuth,
		ClientId: aws.String(clientID),
		AuthParameters: map[string]string{
			"USERNAME": email,
			"PASSWORD": motDePasse,
		},
	})
	if err != nil {
		fatal("InitiateAuth", err)
	}
	if auth.AuthenticationResult == nil || aws.ToString(auth.AuthenticationResult.AccessToken) == "" {
		fatal("InitiateAuth", fmt.Errorf("AuthenticationResult vide, challenge=%s", auth.ChallengeName))
	}
	accessToken := aws.ToString(auth.AuthenticationResult.AccessToken)
	etape("InitiateAuth USER_PASSWORD_AUTH -> access/id/refresh tokens reçus")

	user, err := client.GetUser(ctx, &cognitoidentityprovider.GetUserInput{
		AccessToken: aws.String(accessToken),
	})
	if err != nil {
		fatal("GetUser", err)
	}
	emailTrouve := ""
	for _, attr := range user.UserAttributes {
		if aws.ToString(attr.Name) == "email" {
			emailTrouve = aws.ToString(attr.Value)
		}
	}
	if emailTrouve != email {
		fatal("GetUser", fmt.Errorf("email=%q, attendu %q", emailTrouve, email))
	}
	etape("GetUser -> Username=%s email=%s", aws.ToString(user.Username), emailTrouve)

	if _, err := client.CreateGroup(ctx, &cognitoidentityprovider.CreateGroupInput{
		UserPoolId:  aws.String(poolID),
		GroupName:   aws.String("conformance"),
		Description: aws.String("Groupe du test de conformité SDK Go"),
		Precedence:  aws.Int32(5),
	}); err != nil {
		fatal("CreateGroup", err)
	}
	if _, err := client.AdminAddUserToGroup(ctx, &cognitoidentityprovider.AdminAddUserToGroupInput{
		UserPoolId: aws.String(poolID),
		Username:   aws.String(email),
		GroupName:  aws.String("conformance"),
	}); err != nil {
		fatal("AdminAddUserToGroup", err)
	}
	groupes, err := client.AdminListGroupsForUser(ctx, &cognitoidentityprovider.AdminListGroupsForUserInput{
		UserPoolId: aws.String(poolID),
		Username:   aws.String(email),
	})
	if err != nil {
		fatal("AdminListGroupsForUser", err)
	}
	trouve := false
	for _, g := range groupes.Groups {
		if aws.ToString(g.GroupName) == "conformance" {
			trouve = true
		}
	}
	if !trouve {
		fatal("AdminListGroupsForUser", fmt.Errorf("groupe 'conformance' absent de %v", groupes.Groups))
	}
	etape("CreateGroup + AdminAddUserToGroup + AdminListGroupsForUser -> [conformance]")

	fmt.Println("[awssdk] SUCCÈS : SDK AWS Go v2 officiel, endpoint seul changé, parcours complet")
}
