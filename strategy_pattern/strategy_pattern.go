package main

import "context"

// Implement example Strategy Pattern
// discount algorithm
// Use interface, open/close principle

type AuthStrategy interface {
	Login(ctx context.Context, credential string) (string, error)
}

type AuthContext struct {
	strategy AuthStrategy
}

func (a *AuthContext) SetStrategy(s AuthStrategy) {
	a.strategy = s

}

type JWTAuth struct{}

func (JWTAuth) Login(ctx context.Context, credential string) (string, error) {
	return "token-for-jwt-" + credential, nil
}

type GoogleAuth struct{}

func (GoogleAuth) Login(ctx context.Context, credential string) (string, error) {
	return "token-for-google-" + credential, nil
}

func main() {
	authContext := &AuthContext{}
	authContext.SetStrategy(GoogleAuth{})
	token, err := authContext.strategy.Login(context.Background(), "user123")
	if err != nil {
		panic(err)
	}
	println(token)

}
