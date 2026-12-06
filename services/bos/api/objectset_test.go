package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/baidubce/bce-sdk-go/bce"
	"github.com/baidubce/bce-sdk-go/util"
)

// captureTransport records the last request and returns a 200 response with respBody.
type captureTransport struct {
	req      *http.Request
	body     string
	respBody string
}

func (c *captureTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	c.req = r
	c.body = ""
	if r.Body != nil {
		b, err := io.ReadAll(r.Body)
		if err != nil {
			return nil, err
		}
		c.body = string(b)
	}
	header := http.Header{}
	header.Set("x-bce-request-id", "objectset-request-id")
	return &http.Response{
		StatusCode: http.StatusOK,
		Status:     http.StatusText(http.StatusOK),
		Header:     header,
		Body:       io.NopCloser(strings.NewReader(c.respBody)),
		Request:    r,
	}, nil
}

func attachCaptureClient(client *bce.BceClient, respBody string) *captureTransport {
	ct := &captureTransport{respBody: respBody}
	client.HTTPClient = &http.Client{Transport: ct}
	return ct
}

func checkObjectSetRequest(t *testing.T, ct *captureTransport, method, subResource string,
	params map[string]string) {
	ExpectEqual(t, true, ct.req != nil)
	ExpectEqual(t, method, ct.req.Method)
	ExpectEqual(t, "/test-bucket", ct.req.URL.Path)
	query := ct.req.URL.Query()
	_, ok := query[subResource]
	ExpectEqual(t, true, ok)
	ExpectEqual(t, len(params)+1, len(query))
	for k, v := range params {
		ExpectEqual(t, v, query.Get(k))
	}
}

// checkObjectSetCommonErrors covers option error, send request error and 404 response.
func checkObjectSetCommonErrors(t *testing.T, client *bce.BceClient, call func(opts ...Option) error) {
	ExpectEqual(t, optionError, call(ErrorOption))
	AttachMockHttpClientError(t, client, fmt.Errorf("IO Error"))
	err := call()
	ExpectEqual(t, true, err != nil)
	ExpectEqual(t, true, strings.Contains(err.Error(), "IO Error"))
	AttachMockHttpClientRespFail(t, client, util.RoundTripperOpts404)
	ExpectEqual(t, bceServiceErro404, call())
}

func checkJsonBodyError(t *testing.T, client *bce.BceClient, result interface{}, call func() error) {
	AttachMockHttpClientJsonBodyError(t, client)
	jsonDecoder := json.NewDecoder(bytes.NewBufferString(errorJsonBody))
	ExpectEqual(t, jsonDecoder.Decode(result), call())
}

func TestPutBucketObjectSetConfiguration(t *testing.T) {
	client, err := NewMockBosClient()
	ExpectEqual(t, nil, err)
	bucket := "test-bucket"
	args := &BucketObjectSetConfigurationArgs{PathLevel: 2, StorageQuota: 1024, ObjectCountQuota: 1000}
	//case1: ok
	ct := attachCaptureClient(client, "")
	err = PutBucketObjectSetConfiguration(client, bucket, args, nil)
	ExpectEqual(t, nil, err)
	checkObjectSetRequest(t, ct, http.MethodPut, "objectsetconfiguration", nil)
	ExpectEqual(t, `{"pathLevel":2,"storageQuota":1024,"objectCountQuota":1000}`, ct.body)
	//case2: zero quota is sent explicitly
	err = PutBucketObjectSetConfiguration(client, bucket, &BucketObjectSetConfigurationArgs{PathLevel: 1}, nil)
	ExpectEqual(t, nil, err)
	ExpectEqual(t, `{"pathLevel":1,"storageQuota":0,"objectCountQuota":0}`, ct.body)
	//case3: nil args
	err = PutBucketObjectSetConfiguration(client, bucket, nil, nil)
	ExpectEqual(t, bce.NewBceClientError("objectset configuration should not be nil"), err)
	//case4: common errors
	checkObjectSetCommonErrors(t, client, func(opts ...Option) error {
		return PutBucketObjectSetConfiguration(client, bucket, args, nil, opts...)
	})
}

func TestGetBucketObjectSetConfiguration(t *testing.T) {
	client, err := NewMockBosClient()
	ExpectEqual(t, nil, err)
	bucket := "test-bucket"
	//case1: ok
	ct := attachCaptureClient(client, `{"pathLevel": 2, "storageQuota": 1024, "objectCountQuota": 1000}`)
	res, err := GetBucketObjectSetConfiguration(client, bucket, nil)
	ExpectEqual(t, nil, err)
	checkObjectSetRequest(t, ct, http.MethodGet, "objectsetconfiguration", nil)
	ExpectEqual(t, 2, res.PathLevel)
	ExpectEqual(t, 1024, res.StorageQuota)
	ExpectEqual(t, 1000, res.ObjectCountQuota)
	ExpectEqual(t, "objectset-request-id", res.RequestId)
	//case2: common errors
	checkObjectSetCommonErrors(t, client, func(opts ...Option) error {
		res, err := GetBucketObjectSetConfiguration(client, bucket, nil, opts...)
		ExpectEqual(t, nil, res)
		return err
	})
	//case3: parse json body fail
	checkJsonBodyError(t, client, &BucketObjectSetConfigurationResult{}, func() error {
		_, err := GetBucketObjectSetConfiguration(client, bucket, nil)
		return err
	})
}

func TestPutObjectSet(t *testing.T) {
	client, err := NewMockBosClient()
	ExpectEqual(t, nil, err)
	bucket := "test-bucket"
	//case1: ok without args, no request body
	ct := attachCaptureClient(client, "")
	err = PutObjectSet(client, bucket, "a/b/c/", nil, nil)
	ExpectEqual(t, nil, err)
	checkObjectSetRequest(t, ct, http.MethodPut, "objectset", map[string]string{"ObjectSetName": "a/b/c/"})
	ExpectEqual(t, true, strings.Contains(ct.req.URL.RawQuery, "ObjectSetName=a%2Fb%2Fc%2F"))
	ExpectEqual(t, "", ct.body)
	//case1.1: with tags, body format follows controller api_objectset.go putObjectSetBody
	args := &PutObjectSetArgs{TagSet: &ObjectSetTagSet{Tags: []ObjectSetTag{
		{Key: "env", Value: "test"}, {Key: "team", Value: "bos"}}}}
	err = PutObjectSet(client, bucket, "a/b/c/", args, nil)
	ExpectEqual(t, nil, err)
	checkObjectSetRequest(t, ct, http.MethodPut, "objectset", map[string]string{"ObjectSetName": "a/b/c/"})
	ExpectEqual(t, `{"tagSet":{"tags":[{"key":"env","value":"test"},{"key":"team","value":"bos"}]}}`, ct.body)
	//case1.2: empty args
	err = PutObjectSet(client, bucket, "a/b/c/", &PutObjectSetArgs{}, nil)
	ExpectEqual(t, nil, err)
	ExpectEqual(t, `{}`, ct.body)
	//case2: empty name
	ExpectEqual(t, bce.NewBceClientError("objectSetName should not be empty"),
		PutObjectSet(client, bucket, "", nil, nil))
	//case3: common errors
	checkObjectSetCommonErrors(t, client, func(opts ...Option) error {
		return PutObjectSet(client, bucket, "a/b/c/", args, nil, opts...)
	})
}

func TestGetObjectSet(t *testing.T) {
	client, err := NewMockBosClient()
	ExpectEqual(t, nil, err)
	bucket := "test-bucket"
	//case1: ok
	// body format captured from the sandbox server
	ct := attachCaptureClient(client, `{"objectSet":{"objectSetName":"a/b/c/","tagSet":{"tags":null}}}`)
	res, err := GetObjectSet(client, bucket, "a/b/c/", nil)
	ExpectEqual(t, nil, err)
	checkObjectSetRequest(t, ct, http.MethodGet, "objectset", map[string]string{"ObjectSetName": "a/b/c/"})
	ExpectEqual(t, "a/b/c/", res.ObjectSet.ObjectSetName)
	ExpectEqual(t, true, res.ObjectSet.TagSet != nil)
	ExpectEqual(t, 0, len(res.ObjectSet.TagSet.Tags))
	ExpectEqual(t, "objectset-request-id", res.RequestId)
	//case1.1: with tags, format follows controller api_objectset.go objectSetTagSetBody
	attachCaptureClient(client, `{"objectSet":{"objectSetName":"a/b/c/",`+
		`"tagSet":{"tags":[{"key":"k1","value":"v1"},{"key":"k2","value":""}]}}}`)
	res, err = GetObjectSet(client, bucket, "a/b/c/", nil)
	ExpectEqual(t, nil, err)
	ExpectEqual(t, []ObjectSetTag{{Key: "k1", Value: "v1"}, {Key: "k2", Value: ""}}, res.ObjectSet.TagSet.Tags)
	//case1.2: tagSet absent
	attachCaptureClient(client, `{"objectSet":{"objectSetName":"a/b/c/"}}`)
	res, err = GetObjectSet(client, bucket, "a/b/c/", nil)
	ExpectEqual(t, nil, err)
	ExpectEqual(t, true, res.ObjectSet.TagSet == nil)
	//case1.3: omitempty on marshal
	b, _ := json.Marshal(ObjectSetSummary{ObjectSetName: "a/b/c/"})
	ExpectEqual(t, `{"objectSetName":"a/b/c/"}`, string(b))
	b, _ = json.Marshal(ObjectSetSummary{ObjectSetName: "a/b/c/", TagSet: &ObjectSetTagSet{}})
	ExpectEqual(t, `{"objectSetName":"a/b/c/","tagSet":{}}`, string(b))
	//case2: empty name
	res, err = GetObjectSet(client, bucket, "", nil)
	ExpectEqual(t, bce.NewBceClientError("objectSetName should not be empty"), err)
	ExpectEqual(t, nil, res)
	//case3: common errors
	checkObjectSetCommonErrors(t, client, func(opts ...Option) error {
		res, err := GetObjectSet(client, bucket, "a/b/c/", nil, opts...)
		ExpectEqual(t, nil, res)
		return err
	})
	//case4: parse json body fail
	checkJsonBodyError(t, client, &GetObjectSetResult{}, func() error {
		_, err := GetObjectSet(client, bucket, "a/b/c/", nil)
		return err
	})
}

func TestDeleteObjectSet(t *testing.T) {
	client, err := NewMockBosClient()
	ExpectEqual(t, nil, err)
	bucket := "test-bucket"
	//case1: ok
	ct := attachCaptureClient(client, "")
	err = DeleteObjectSet(client, bucket, "a/b/c/", nil)
	ExpectEqual(t, nil, err)
	checkObjectSetRequest(t, ct, http.MethodDelete, "objectset", map[string]string{"ObjectSetName": "a/b/c/"})
	//case2: empty name
	ExpectEqual(t, bce.NewBceClientError("objectSetName should not be empty"), DeleteObjectSet(client, bucket, "", nil))
	//case3: common errors
	checkObjectSetCommonErrors(t, client, func(opts ...Option) error {
		return DeleteObjectSet(client, bucket, "a/b/c/", nil, opts...)
	})
}

func TestListObjectSet(t *testing.T) {
	client, err := NewMockBosClient()
	ExpectEqual(t, nil, err)
	bucket := "test-bucket"
	respBody := `{
		"objectSets": [{"objectSetName": "a/b/c/"}, {"objectSetName": "a/b/d/"}],
		"isTruncated": true,
		"nextMarker": "a/b/d/"
	}`
	//case1: ok with all args
	ct := attachCaptureClient(client, respBody)
	args := &ListObjectSetArgs{Prefix: "a/b/", Marker: "a/b/a/", MaxKeys: 100}
	res, err := ListObjectSet(client, bucket, args, nil)
	ExpectEqual(t, nil, err)
	checkObjectSetRequest(t, ct, http.MethodGet, "objectsets",
		map[string]string{"prefix": "a/b/", "marker": "a/b/a/", "max-keys": "100"})
	ExpectEqual(t, true, res.IsTruncated)
	ExpectEqual(t, "a/b/d/", res.NextMarker)
	ExpectEqual(t, 2, len(res.ObjectSets))
	ExpectEqual(t, "a/b/c/", res.ObjectSets[0].ObjectSetName)
	ExpectEqual(t, "a/b/d/", res.ObjectSets[1].ObjectSetName)
	ExpectEqual(t, "objectset-request-id", res.RequestId)
	//case1.1: tags filter is encoded as one "tags" query value
	_, err = ListObjectSet(client, bucket, &ListObjectSetArgs{Tags: []ObjectSetTag{
		{Key: "env", Value: "test"}, {Key: "team", Value: "a=b"}}}, nil)
	ExpectEqual(t, nil, err)
	checkObjectSetRequest(t, ct, http.MethodGet, "objectsets", map[string]string{"tags": "env=test&team=a=b"})
	ExpectEqual(t, true, strings.Contains(ct.req.URL.RawQuery, "tags=env%3Dtest%26team%3Da%3Db"))
	//case2: nil args and zero MaxKeys send no optional params
	_, err = ListObjectSet(client, bucket, nil, nil)
	ExpectEqual(t, nil, err)
	checkObjectSetRequest(t, ct, http.MethodGet, "objectsets", nil)
	_, err = ListObjectSet(client, bucket, &ListObjectSetArgs{}, nil)
	ExpectEqual(t, nil, err)
	checkObjectSetRequest(t, ct, http.MethodGet, "objectsets", nil)
	//case3: common errors
	checkObjectSetCommonErrors(t, client, func(opts ...Option) error {
		res, err := ListObjectSet(client, bucket, args, nil, opts...)
		ExpectEqual(t, nil, res)
		return err
	})
	//case4: parse json body fail
	checkJsonBodyError(t, client, &ListObjectSetResult{}, func() error {
		_, err := ListObjectSet(client, bucket, args, nil)
		return err
	})
}

func TestGetObjectSetStorage(t *testing.T) {
	client, err := NewMockBosClient()
	ExpectEqual(t, nil, err)
	bucket := "test-bucket"
	// key case follows the API doc example, json decoding is case-insensitive
	respBody := `{
		"totalStorageStat": {"Storage": 10050, "ObjectCount": 807},
		"standardStorageStat": {"storage": 10000, "objectCount": 800},
		"standardIAStorageStat": {"storage": 10, "objectCount": 1},
		"coldStorageStat": {"storage": 20, "objectCount": 2},
		"archiveStorageStat": {"storage": 5, "objectCount": 1},
		"mazStandardStorageStat": {"storage": 6, "objectCount": 1},
		"mazStandardIAStorageStat": {"storage": 7, "objectCount": 1},
		"mazColdStorageStat": {"storage": 2, "objectCount": 1}
	}`
	//case1: ok
	ct := attachCaptureClient(client, respBody)
	res, err := GetObjectSetStorage(client, bucket, "a/b/c/", nil)
	ExpectEqual(t, nil, err)
	checkObjectSetRequest(t, ct, http.MethodGet, "objectsetstorage", map[string]string{"ObjectSetName": "a/b/c/"})
	ExpectEqual(t, ObjectSetStorageStat{Storage: 10050, ObjectCount: 807}, res.TotalStorageStat)
	ExpectEqual(t, ObjectSetStorageStat{Storage: 10000, ObjectCount: 800}, res.StandardStorageStat)
	ExpectEqual(t, ObjectSetStorageStat{Storage: 10, ObjectCount: 1}, res.StandardIAStorageStat)
	ExpectEqual(t, ObjectSetStorageStat{Storage: 20, ObjectCount: 2}, res.ColdStorageStat)
	ExpectEqual(t, ObjectSetStorageStat{Storage: 5, ObjectCount: 1}, res.ArchiveStorageStat)
	ExpectEqual(t, ObjectSetStorageStat{Storage: 6, ObjectCount: 1}, res.MazStandardStorageStat)
	ExpectEqual(t, ObjectSetStorageStat{Storage: 7, ObjectCount: 1}, res.MazStandardIAStorageStat)
	ExpectEqual(t, ObjectSetStorageStat{Storage: 2, ObjectCount: 1}, res.MazColdStorageStat)
	ExpectEqual(t, "objectset-request-id", res.RequestId)
	//case2: empty name
	res, err = GetObjectSetStorage(client, bucket, "", nil)
	ExpectEqual(t, bce.NewBceClientError("objectSetName should not be empty"), err)
	ExpectEqual(t, nil, res)
	//case3: common errors
	checkObjectSetCommonErrors(t, client, func(opts ...Option) error {
		res, err := GetObjectSetStorage(client, bucket, "a/b/c/", nil, opts...)
		ExpectEqual(t, nil, res)
		return err
	})
	//case4: parse json body fail
	checkJsonBodyError(t, client, &GetObjectSetStorageResult{}, func() error {
		_, err := GetObjectSetStorage(client, bucket, "a/b/c/", nil)
		return err
	})
}

func TestPutObjectSetQuota(t *testing.T) {
	client, err := NewMockBosClient()
	ExpectEqual(t, nil, err)
	bucket := "test-bucket"
	args := &ObjectSetQuotaArgs{StorageQuota: 1024, ObjectCountQuota: 1000}
	//case1: ok
	ct := attachCaptureClient(client, "")
	err = PutObjectSetQuota(client, bucket, "a/b/c/", args, nil)
	ExpectEqual(t, nil, err)
	checkObjectSetRequest(t, ct, http.MethodPut, "objectsetquota", map[string]string{"ObjectSetName": "a/b/c/"})
	ExpectEqual(t, `{"storageQuota":1024,"objectCountQuota":1000}`, ct.body)
	//case2: invalid arguments
	ExpectEqual(t, bce.NewBceClientError("objectSetName should not be empty"),
		PutObjectSetQuota(client, bucket, "", args, nil))
	ExpectEqual(t, bce.NewBceClientError("objectset quota should not be nil"),
		PutObjectSetQuota(client, bucket, "a/b/c/", nil, nil))
	//case3: common errors
	checkObjectSetCommonErrors(t, client, func(opts ...Option) error {
		return PutObjectSetQuota(client, bucket, "a/b/c/", args, nil, opts...)
	})
}

func TestGetObjectSetQuota(t *testing.T) {
	client, err := NewMockBosClient()
	ExpectEqual(t, nil, err)
	bucket := "test-bucket"
	//case1: ok
	ct := attachCaptureClient(client, `{"storageQuota": 1024, "objectCountQuota": 1000}`)
	res, err := GetObjectSetQuota(client, bucket, "a/b/c/", nil)
	ExpectEqual(t, nil, err)
	checkObjectSetRequest(t, ct, http.MethodGet, "objectsetquota", map[string]string{"ObjectSetName": "a/b/c/"})
	ExpectEqual(t, 1024, res.StorageQuota)
	ExpectEqual(t, 1000, res.ObjectCountQuota)
	ExpectEqual(t, "objectset-request-id", res.RequestId)
	//case2: empty name
	res, err = GetObjectSetQuota(client, bucket, "", nil)
	ExpectEqual(t, bce.NewBceClientError("objectSetName should not be empty"), err)
	ExpectEqual(t, nil, res)
	//case3: common errors
	checkObjectSetCommonErrors(t, client, func(opts ...Option) error {
		res, err := GetObjectSetQuota(client, bucket, "a/b/c/", nil, opts...)
		ExpectEqual(t, nil, res)
		return err
	})
	//case4: parse json body fail
	checkJsonBodyError(t, client, &ObjectSetQuotaResult{}, func() error {
		_, err := GetObjectSetQuota(client, bucket, "a/b/c/", nil)
		return err
	})
}

// swallowErrClient drops the error of the underlying SendRequest, so that a failed
// response reaches the resp.IsFail() check of sendObjectSetRequest
type swallowErrClient struct {
	*bce.BceClient
}

func (c *swallowErrClient) SendRequest(req *bce.BceRequest, resp *bce.BceResponse) error {
	_ = c.BceClient.SendRequest(req, resp)
	return nil
}

func TestSendObjectSetRequest(t *testing.T) {
	client, err := NewMockBosClient()
	ExpectEqual(t, nil, err)
	bucket := "test-bucket"
	//case1: body can not be marshaled
	req := newObjectSetRequest(bucket, http.MethodPut, "objectset", "a/b/c/")
	resp, err := sendObjectSetRequest(client, req, make(chan int), nil, nil)
	ExpectEqual(t, nil, resp)
	ExpectEqual(t, true, err != nil)
	ExpectEqual(t, true, strings.Contains(err.Error(), "marshal request body failed"))
	//case2: failed response returned without error by the client
	AttachMockHttpClientRespFail(t, client, util.RoundTripperOpts404)
	req = newObjectSetRequest(bucket, http.MethodGet, "objectset", "a/b/c/")
	resp, err = sendObjectSetRequest(&swallowErrClient{client}, req, nil, nil, nil)
	ExpectEqual(t, nil, resp)
	ExpectEqual(t, bceServiceErro404, err)
}
