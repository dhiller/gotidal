package gotidal

import (
	"context"
	"net/http"
	"reflect"
	"testing"
)

func TestClient_GetPlaylist(t *testing.T) {
	type fields struct {
		httpClient  HTTPClient
		ContentType string
		Environment string
		Token       string
		CountryCode string
	}
	type args struct {
		ctx context.Context
		id  string
	}
	tests := []struct {
		name      string
		fields    fields
		args      args
		want      *Playlist
		wantItems int
		wantErr   bool
	}{
		{
			fields: fields{
				httpClient: &mockHTTPClient{FilePath: "testdata/playlist-items.json", StatusCode: http.StatusOK},
			},
			args: args{
				ctx: context.TODO(),
				id:  "1742",
			},
			wantItems: 12,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &Client{
				httpClient:  tt.fields.httpClient,
				ContentType: tt.fields.ContentType,
				Environment: tt.fields.Environment,
				Token:       tt.fields.Token,
				CountryCode: tt.fields.CountryCode,
			}
			got, err := c.GetPlaylist(tt.args.ctx, tt.args.id)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetPlaylist() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantItems > 0 {
				if len(got.Included) != tt.wantItems {
					t.Errorf("GetPlaylist() len(got.Included) = %v, wantItems = %v", len(got.Included), tt.wantItems)
					return
				}
			} else if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("GetPlaylist() got = %v, want %v", got, tt.want)
			}
		})
	}
}
