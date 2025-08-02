package main

func main() {

	gcpDeployer, err := NewGCPDeployer()
	if err != nil {
		// #TODO: handle error
	}

	ctfBot, err := NewCTFBot(Passive, gcpDeployer, "/home/asritha/cybersex/ctf-bot-test-repo/")
	if err != nil {
		// #TODO: handle error
	}

	ctfBot.DeployChallenges()
}
