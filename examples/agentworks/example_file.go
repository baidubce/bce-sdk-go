package agentworkexamples

import (
	"fmt"

	"github.com/baidubce/bce-sdk-go/services/agentworks"
)

// UploadFile - upload a local file to the account file area
func UploadFile(path string) {
	ak, sk, endpoint := "Your AK", "Your SK", "aw-harness.bj.baidubce.com"
	client, _ := agentworks.NewClient(ak, sk, endpoint)

	args, err := agentworks.UploadFileFromPath(path)
	if err != nil {
		panic(err)
	}
	file, err := client.UploadFile(args)
	if err != nil {
		panic(err)
	}
	fmt.Printf("UploadFile success: fileId=%s name=%s\n", file.FileId, file.Name)
}

// ListFiles - list account files
func ListFiles() {
	ak, sk, endpoint := "Your AK", "Your SK", "aw-harness.bj.baidubce.com"
	client, _ := agentworks.NewClient(ak, sk, endpoint)

	result, err := client.ListFiles(&agentworks.ListFilesArgs{
		Source:   agentworks.FileSourceUserUpload,
		PageNo:   1,
		PageSize: 20,
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("ListFiles success: total=%d size=%d\n", result.Total, result.Size)
}

// DownloadFile - download a file to a local path
func DownloadFile(fileId, savePath string) {
	ak, sk, endpoint := "Your AK", "Your SK", "aw-harness.bj.baidubce.com"
	client, _ := agentworks.NewClient(ak, sk, endpoint)

	n, err := client.DownloadFileToPath(&agentworks.DownloadFileArgs{FileId: fileId}, savePath)
	if err != nil {
		panic(err)
	}
	fmt.Printf("DownloadFile success: %d bytes written to %s\n", n, savePath)
}

// DeleteFile - delete an account file record
func DeleteFile(fileId string) {
	ak, sk, endpoint := "Your AK", "Your SK", "aw-harness.bj.baidubce.com"
	client, _ := agentworks.NewClient(ak, sk, endpoint)

	result, err := client.DeleteFile(&agentworks.DeleteFileArgs{FileId: fileId})
	if err != nil {
		panic(err)
	}
	fmt.Printf("DeleteFile success: ok=%v\n", result.Ok)
}
