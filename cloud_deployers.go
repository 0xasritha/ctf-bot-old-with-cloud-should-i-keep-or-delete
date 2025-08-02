package main

import (
	"cloud.google.com/go/storage"
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
)

type CloudDeployer interface {
	Deploy(c *Challenge) error
}

type AWS struct{}
type GCP struct {
	// Authentication to GCP happens implicitly via ADC (Application Default Credentials)
	staticAssetsStorageBucketName string
	projectId                     string
	storageClient                 *storage.Client
}

func NewGCPDeployer() (*GCP, error) { //#TODO: need error?
	// #TODO: should not have defaults?
	var projectId, staticAssetsStorageBucketName string
	var ok bool

	if projectId, ok = os.LookupEnv("GCP_PROJECT_ID"); !ok {
		projectId = "ctfd-467117"
	}

	if staticAssetsStorageBucketName, ok = os.LookupEnv("STATIC_ASSETS_STORAGE_BUCKET_NAME"); !ok {
		staticAssetsStorageBucketName = "ctf-bot-test-static-assets"
	}

	ctx := context.Background()

	// initialize storage client
	storageClient, err := storage.NewClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("storage.NewClient: %w", err)
	}

	// 	defer storageClient.Close() // #TODO: should this be here? would it close out the storage client early?
	return &GCP{
		projectId:                     projectId,
		staticAssetsStorageBucketName: staticAssetsStorageBucketName,
		storageClient:                 storageClient,
	}, nil
}

// TODO: should not be initializing the context separately in each one
func (gcp *GCP) Deploy(c *Challenge) error {
	// #TODO: makes sense to pass needed fields instead of entire c?
	if err := gcp.uploadStaticAssets(c.path + "/"); err != nil { // #TODO: path thing
		return err
	}

	//if err := gcp.deployToVM(c.name, c.category); err != nil {
	//	return err
	//}

	return nil
}

func (gcp *GCP) uploadStaticAssets(challDirPath string) error {
	// https://cloud.google.com/storage/docs/uploading-objects

	fmt.Sprintf("Uploading %s", challDirPath)
	ctx := context.Background()
	staticFilesDir := filepath.Join("/home/asritha/cybersex/ctf-bot-test-repo/", filepath.Dir(challDirPath), "/static/") // #TODO: should not need to do "/static", figure this out -> how will this be passed in from Github Actions?

	//staticAssetsBucket := gcp.storageClient.Bucket(gcp.staticAssetsStorageBucketName)

	// TODO: delete all before pushing? as in completely override?

	err := filepath.WalkDir(staticFilesDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			//		fmt.Println(err)
			return err
		}

		f, err := os.Open(path)
		if err != nil {
			fmt.Println(fmt.Errorf("os.Open: %w", err))
			//	return fmt.Errorf("os.Open: %w", err)
		}
		defer f.Close()
		//ctx, cancel := context.WithTimeout(ctx, time.Second*50) // #TODO: what is point of this?
		//defer cancel()

		o := gcp.storageClient.Bucket(gcp.staticAssetsStorageBucketName).
			Object(d.Name()) // TODO: configure path at `Object(xxxx)`
		// do If(storage.Conditions{DoesNotExist: true}) or smthing like that to only update or create???!

		// dir logic
		//info, err := os.Stat(path)
		//if err != nil {
		//
		//}
		//if info.IsDir() {
		//	if err := createFolder(d.Name(), gcp.staticAssetsStorageBucketName); err != nil {
		//		return err
		//	}
		//}

		//#TODO: uploading the folders as files, not maintaing same structure
		// Upload an object with storage.Writer.
		wc := o.NewWriter(ctx)
		fmt.Println("NAME", d.Name())
		if _, err = io.Copy(wc, f); err != nil {
			// #TODO: return
			fmt.Println(fmt.Errorf("io.Copy: %w", err))
		}
		if err := wc.Close(); err != nil {
			// #TODO: return
			fmt.Println(fmt.Errorf("Writer.Close: %w", err))
		}
		// #TODO: pass in writer?
		//	fmt.Fprintf(w, "Blob %v uploaded.\n", d.Name())
		return nil
	})

	if err != nil {
		// #TODO: handle error
	}

	return nil
}

func (gcp *GCP) deployToVM(name, category string) error {
	// 	ctx := context.Background
	// https://docs.docker.com/engine/security/protect-access/
	// chatgpt.com/c/688a8a62-1c10-832c-a085-b9eba18645cb -> look at last response
	// https://docs.docker.com/engine/daemon/remote-access/
	// https://chatgpt.com/c/688a8e3f-a9f4-832a-b26b-60a8fb4afd5a

	// also confirm there is not a way in the Go SDK to SCP/SSH into instances
	// TODO: just try with the `os....` rn and see if you can execute commands on Github Actions

	challsVMNames := []string{
		"web",
		"misc",
		"pwn",
	}

	if !slices.Contains(challsVMNames, category) {
		return fmt.Errorf("The category %s does not have a VM!", category)
	}

	vmConfig := map[string]string{
		"user":   "asritha",
		"vmName": fmt.Sprintf("%s-challs-vm", category),
		"zone":   "us-central1-a",
	}

	// CHECK THE BELOW OVER, chat generated:

	// COMMAND 1 (clean up old docker compose): gcloud compute ssh ${{ vars.USER }}@$vm_name --zone=${{ vars.ZONE }} --command="DIR=/home/${{ vars.USER }}/challenges/${{ env.challenge }}; if [ -d \$DIR ]; then cd \$DIR && sudo docker compose down; cd .. && rm -rf \$DIR; fi || true"
	shellCmd := fmt.Sprintf(
		`DIR=/home/%s/challenges/%s; `+
			`if [ -d "$DIR" ]; then `+
			`cd "$DIR" && sudo docker compose down && cd .. && rm -rf "$DIR"; `+
			`fi || true`,
		vmConfig["user"], name,
	)

	cmd := exec.Command(
		"gcloud", "compute", "ssh",
		fmt.Sprintf("%s@%s", vmConfig["user"], vmConfig["vmName"]),
		"--zone="+vmConfig["zone"],
		"--command", shellCmd,
	)
	_, err := cmd.CombinedOutput() // #TODO: log out?
	if err != nil {
		return err
	}
	// COMMAND 2: gcloud compute scp --zone=${{ vars.ZONE }} --recurse challenges/${{ env.branch }} ${{ vars.USER }}@$vm_name:/home/${{ vars.USER }}/challenges/${{ env.challenge }}
	// COMMAND 3: gcloud compute ssh ${{ vars.USER }}@$vm_name --zone=${{ vars.ZONE }} --command="cd /home/${{ vars.USER }}/challenges/${{ env.challenge }} && sudo docker compose up --build -d"

	return nil
}
