package gen

import (
	"encoding/json"
	"reflect"
	"testing"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

func TestUserSearchRequestDefaultAndRoundTrip(t *testing.T) {
	if (&UserSearchRequest{}).GetEmailPrefixEnabled() {
		t.Fatal("omitted email prefix mode must default to exact-only")
	}
	request := &UserSearchRequest{
		CallerId: 42, Query: "bou", Limit: 20,
		ContactIds: []int64{43, 44}, EmailPrefixEnabled: true,
	}
	data, err := proto.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	var decoded UserSearchRequest
	if err := proto.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if !proto.Equal(request, &decoded) {
		t.Fatalf("request changed after round trip: %v", &decoded)
	}
}

func TestUserDirectoryResponsePrivacy(t *testing.T) {
	profile := &UserPublicProfile{Id: 42, Name: "Public Name", Avatar: "avatar-key"}
	batch := &UserBatchGetResponse{Users: []*UserPublicProfile{profile}}
	data, err := protojson.Marshal(batch)
	if err != nil {
		t.Fatal(err)
	}
	var decoded struct {
		Users []map[string]json.RawMessage `json:"users"`
	}
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	if len(decoded.Users) != 1 {
		t.Fatalf("expected one profile, got %d", len(decoded.Users))
	}
	fields := profile.ProtoReflect().Descriptor().Fields()
	if fields.Len() != 3 {
		t.Fatalf("public profile must have exactly three fields, got %d", fields.Len())
	}
	for _, name := range []string{"id", "name", "avatar"} {
		if _, ok := decoded.Users[0][name]; !ok {
			t.Fatalf("missing public field %q", name)
		}
	}
	if len(decoded.Users[0]) != 3 {
		t.Fatalf("batch contains non-public fields: %s", data)
	}

	search := &UserSearchResponse{Matches: []*UserSearchMatch{{
		Profile: profile, Username: "private@example.com", IsContact: true,
	}}}
	data, err = proto.Marshal(search)
	if err != nil {
		t.Fatal(err)
	}
	var result UserSearchResponse
	if err := proto.Unmarshal(data, &result); err != nil {
		t.Fatal(err)
	}
	if !proto.Equal(search, &result) {
		t.Fatal("search profile or search-only metadata lost in round trip")
	}
}

func TestUserDirectoryRPCContract(t *testing.T) {
	service := File_users_proto.Services().ByName("Users")
	for _, contract := range []struct {
		method, input, output string
	}{
		{"Search", "UserSearchRequest", "UserSearchResponse"},
		{"BatchGet", "UserBatchGetRequest", "UserBatchGetResponse"},
	} {
		method := service.Methods().ByName(protoreflect.Name(contract.method))
		if method == nil {
			t.Fatalf("missing RPC %s", contract.method)
		}
		if string(method.Input().Name()) != contract.input || string(method.Output().Name()) != contract.output {
			t.Fatalf("unexpected RPC types for %s", contract.method)
		}
	}
	request := &UserBatchGetRequest{Ids: make([]int64, 101)}
	for i := range request.Ids {
		request.Ids[i] = int64(i + 1)
	}
	data, err := proto.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	var result UserBatchGetRequest
	if err := proto.Unmarshal(data, &result); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(request.Ids, result.Ids) {
		t.Fatal("owner batch exceeding 100 IDs changed in round trip")
	}
}
