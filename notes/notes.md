# General 

- `umassredblueteam@gmail.com`, password: `jD5k76&G]0B<<N>b`
  - free credits expire sept 30
  - project: `ctfdbot-test`
- https://docs.google.com/document/d/1Uq3OA1Qfgc3cWUBxpfuCWqf_-4r0szctNktdI-Z3Jlg/edit?tab=t.0

#TODO: 
- all the other `#TODO`/`TODO` within the app 
- have consistent `chall` or `challenge` or `c` everywhere 
- // https://chatgpt.com/s/t_688a5de1abac8191bc0833282f1e6070 for the `GOOGLE_APPLICATION_CREDENTIALS` env
- // #TODO: https://cloud.google.com/docs/authentication/application-default-credentials -> figure out how to set up the Workforce Identity Federation thing
- in Deploy() xxx methods, create the resources (storage bucket, VM, etc.) if it does not exist? -> to substitute terraform
- if going to create VM/ creating VM in Terraform, have some sort of resource alert to autoscale VMs? 
- how to expose ports? with Traefik for even regular VMs without instantiation?  
- having a Docker client thing would make it infra abstracted away (remote docker socket code) 
- have good error handling 

# GCP Go 

- cloud client libraries: https://cloud.google.com/go/docs/reference

https://pkg.go.dev/cloud.google.com/go
 
- package cloud is root of all packages used to access GCP 
- all clients in sub-packages are configurable via client options
- all clients do authentication via Google Application Default Credentials or JSON key file for a service account
    - GCP ADC (recommended way)
    
- ADC looks for credentials in: 
1) `GOOGLE_APPLICATION_CREDENTIALS` env: points to location of credential JSON file
  - JSON file can be: 
    - credential configuration file for Workforce/Workload Identity Federation 
    - service account key: security risk bc compromise service account keys can be used by bad actor 


2) credential file created by `gcloud auth application-default login`
3) attached serviceaccount 


# Terraform needs to make: 


-------------------
Behaviour Brainstorm: 
- https://chatgpt.com/s/t_688a85d4c5c881919e10c35867db5e33

- external Redis 
- **challenge slug**: short, unique, URL and filesystem safe identifier for each challenge; human readable, not an opaque UUID (ex. `buffer-overflow`)
    - #TODO: use UUIDs instead? would prevent ppl from having speical characters in their chall path names 


- snapshot CTFd state on each sync, compare hashes 

- `last_repo_sha`: Git commit that drove last successful sync 
- `last_ctfd_hash`: Hash of CTFd JSON we last saw 
- `locked: false`: whether this slug is currently blocked for review 

- on every push to `main`: 
    - fetch CTFd, compare, decision matrix, if fail -> skip and lock for admin review

    - for each "failed slug", can accept repo, accept CTFd?, or do some weird merge logic -> also how will this look like, a third "restore workflow"? i think have restore workflows for both "pull in from CTFd, then unlock" OR "override CTFd, then unlock"
    - after running the above workflow, then would call "isSync" checker workfow

- how should it "notify admins", or should say at bottom, failed, notify admins? 

WORKFLOWS: 
    - ISSYNC? (all)
    - SYNC? (all)
    - ADMIN ONLY: RESTORE_SYNC
        - (specific chall)
        - (pull in from CTFd and override REPO for that chall OR override CTFd and push from repo?)

--------
Ideal behaviour: 

- two modes: 
    - "override": will always override whatever is on CTFd (current mode) 
    - "passive": will just error out for a specific challenge if there is any deferring info of the last CTFd state vs what it just pulls in - meaning someone manually changed it, require manual resolution 
        - or discrepenacy between what it is about to apply vs previous state? -> idfk figure this logic out  



# Om CTFd Uploader Code 

```
/ctf-uploader
/test
upload.sh 
```

- currently uses `bucket_name` to know where a challenge static assets are hosted then includes that in the description? 

- two modes: 
    - #TODO: make these into env vars 
    - checking mode 
        - args: `CHALLENGE_PATH`, `DEFAULT_PATH`
    - upload? mode 
        - args: `CHALLENGE_PATH`, `DEFAULT_PATH`, `CONNECTION_INFO`, `TOKEN`, `BUCKET_NAME`



- `challenge.go`: 
    - structs: 
        - `ChallengeCTFdInfo`: uses the above 4 structs ^
            - `DynamicChallengeInfo`
            - `Flag`
            - `Requirements`
            - `Hint`
    - `ChallengeInfraInfo`
        - `Port`
    - `Challenge`
        - `ChallengeInfraInfo`
        - `ChallengeCTFdInfo`
    - `Challenges`: used to store all challenges 
    - functions: 
        - `readChallengeYaml`: parses YAML file into `Challenge` struct 
            - //#TODO: make this into uppercase YAML?
        - `addFiles`
        - `getDescriptionWithFiles`
        - `hintsValidator`
        - `validate`: performs validation on `Challenges` with validator package 
        - `LoadChallenges() (*Challenges, error)`: reads all challenges from base_path directory, returns a `*Challenges` that has an array of `Challenge` instances that are filled in based on parsing their `info.yaml` + contains a field pointing to thier files? (#TODO: not yet sure about how this one works), also fills in defaults as necessary; also validates all the challenge structs based on `validate` package    


- `ctfd.go`: 
    - #TODO: i think comment formatting might be messed up, fix? 
    - structs: 
        - `CTFdConfig`
        - `CTFdMap` (generic) 
        - `CTFd`
        - `CTFdChallenge`
        - `CTFdFlag`
        - `CTFdHint`
        - `CTFdTag`
    - functions:
        - convert CTFd resources: 
            - `toFlag()`
            - `toHint()`
        - CTFd Map Stuff
            - `init`
            - `add`
        - API Helper Methods 
            - `sendRequest`
            - `upadteMappedResource`
        - Get CTFd resources
            - `getChallengeIDs`
            - `getFlags`
            - `getHints`
            - `getTags`
            - `createCTFD`: calls all the above `getxxx` methods
        - ...
        - `UpdateChallenges`


- `main.go`, `main()`: 
    - 1. calls `LoadChallenges()`
    - 2. creates a `CTFdConfig{}` w/ arg values, then calls `config.createCTFD()`, then `ctfd.UpdateChallenges`


