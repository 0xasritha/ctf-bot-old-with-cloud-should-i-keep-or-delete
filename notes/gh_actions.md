# Github Actions

- https://docs.github.com/en/actions/how-tos/write-workflows/choose-where-workflows-run/choose-the-runner-for-a-job
- need to figure out how the code going to "read the files" on the filesystem 

## Overview 

- GH Actions workflow is triggered when **event** occurs in repo. 
  - event: specific activity in a repo that triggers a workflow run (https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows) 
  - ex. event: pull request being opened 
  - workflow: contains one or more **jobs** that run in sequential order or in parallel; defined in YAML; triggered manually or by event 
    - can reuse workflows within workflows 
    - each job runs inside its own virtual machine **runner** or inside a container 
    - **job**: set of **steps** in a workflow that is executed on the same runner 
      - each step is a shell script or reusable **action**
      - steps can share data (executed on same runner) + be dependent on one another
      - jobs themseleves have no dependencies and run in parallel
      - ex. can have matrix multiple jobs run with matrix options   
      - find reusable automations here https://docs.github.com/en/actions/how-tos/reuse-automations (need one for pull github repo?)
      - **runner**: server that runs your workflows when they are triggered; each runner can run a single job at a time 

- ex. event -> 
  - Runner1
    - Job1
      - Step 1
      - Step 2
      - etc. 

---
GH action: 
- should run on every commit to main 
- job: 
  - should access repo contents somehow? 
  - run the binary 
  - would need secrets + variables, for now just hardcode and add comment
  - https://docs.github.com/en/actions/tutorials/build-and-test-code/go -> have this automatically build then run it on repo with the binary ?


```

ls "${GITHUB_WORKSPACE%/}/challenges" # should get the list of challenge categories 
#---
# shopt -s globstar      # enable ** recursive globbing
workspace="${GITHUB_WORKSPACE%/}"

for f in "$workspace"/**/info.yaml; do
  [ -e "$f" ] || continue

  # get the directory containing info.yaml
  dir="${f%/*}"           

  # basename of that dir is the challenge name
  challenge="${dir##*/}"  

  # strip off the challenge, then basename is the category
  category="${dir%/*}"    
  category="${category##*/}"

  echo "Category: $category, Challenge: $challenge"
done | sort -u
```




- reusable job called "DeployChallenge"
    - for each directory with an `info.yaml` 
    -  
