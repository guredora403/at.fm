package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/bluesky-social/indigo/api/atproto"
	"github.com/bluesky-social/indigo/atproto/identity"
	"github.com/bluesky-social/indigo/atproto/syntax"
	lexutil "github.com/bluesky-social/indigo/lex/util"
	"github.com/bluesky-social/indigo/xrpc"
	atfmschema "github.com/guredora403/at.fm/api/atfm"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/labstack/gommon/log"
)

type ListenbrainzSubmitRequest struct {
	ListenType string                   `json:"listen_type"`
	Payload    []ListenbrainzListenItem `json:"payload"`
}

type ListenbrainzListenItem struct {
	ListenedAt    int64                     `json:"listened_at"`
	TrackMetadata ListenbrainzTrackMetadata `json:"track_metadata"`
}

type ListenbrainzTrackMetadata struct {
	ArtistName string `json:"artist_name"`
	TrackName  string `json:"track_name"`

	ReleaseName    string                      `json:"release_name"`
	AdditionalInfo *ListenbrainzAdditionalInfo `json:"additional_info"`
}

type ListenbrainzAdditionalInfo struct {
	ArtistMBIDs      []string `json:"artist_mbids"`
	ReleaseGroupMBID string   `json:"release_group_mbid"`
	ReleaseMBID      string   `json:"release_mbid"`
	RecordingMBID    string   `json:"recording_mbid"`
	TrackMBID        string   `json:"track_mbid"`
	WorkMBIDs        []string `json:"work_mbids"`

	TrackNumber int64    `json:"tracknumber"`
	ISRC        string   `json:"isrc"`
	SpotifyID   string   `json:"spotify_id"`
	Tags        []string `json:"tags"`

	MediaPlayer              string `json:"media_player"`
	MediaPlayerVersion       string `json:"media_player_version"`
	SubmissionClient         string `json:"submission_client"`
	SubmissionClientVersion  string `json:"submission_client_version"`
	OriginalSubmissionClient string `json:"original_submission_client"`

	MusicService     string `json:"music_service"`
	MusicServiceName string `json:"music_service_name"`
	OriginURL        string `json:"origin_url"`

	DurationMS     *int64 `json:"duration_ms"`
	DurationSec    *int64 `json:"duration"`
	DurationPlayed *int64 `json:"duration_played"`
}

func makeNowPlayingRecordFromListenbrainz(item ListenbrainzListenItem) *atfmschema.Nowplaying {
	return &atfmschema.Nowplaying{
		LexiconTypeID: "com.guredora.atfm.nowplaying",
		TrackMetadata: &atfmschema.Nowplaying_TrackMetadata{
			Artist_name:  item.TrackMetadata.ArtistName,
			Track_name:   item.TrackMetadata.TrackName,
			Release_name: &item.TrackMetadata.ReleaseName,
			Additional_info: &atfmschema.Nowplaying_TrackMetadata_Additional_info{
				Artist_mbids:               item.TrackMetadata.AdditionalInfo.ArtistMBIDs,
				Release_group_mbid:         &item.TrackMetadata.AdditionalInfo.ReleaseGroupMBID,
				Release_mbid:               &item.TrackMetadata.AdditionalInfo.ReleaseMBID,
				Recording_mbid:             &item.TrackMetadata.AdditionalInfo.RecordingMBID,
				Track_mbid:                 &item.TrackMetadata.AdditionalInfo.TrackMBID,
				Work_mbids:                 item.TrackMetadata.AdditionalInfo.WorkMBIDs,
				Tracknumber:                &item.TrackMetadata.AdditionalInfo.TrackNumber,
				Isrc:                       &item.TrackMetadata.AdditionalInfo.ISRC,
				Spotify_id:                 &item.TrackMetadata.AdditionalInfo.SpotifyID,
				Tags:                       item.TrackMetadata.AdditionalInfo.Tags,
				Media_player:               &item.TrackMetadata.AdditionalInfo.MediaPlayer,
				Media_player_version:       &item.TrackMetadata.AdditionalInfo.MediaPlayerVersion,
				Submission_client:          &item.TrackMetadata.AdditionalInfo.SubmissionClient,
				Submission_client_version:  &item.TrackMetadata.AdditionalInfo.SubmissionClientVersion,
				Original_submission_client: &item.TrackMetadata.AdditionalInfo.OriginalSubmissionClient,
				Duration:                   item.TrackMetadata.AdditionalInfo.DurationSec,
				Duration_ms:                item.TrackMetadata.AdditionalInfo.DurationMS,
				Duration_played:            item.TrackMetadata.AdditionalInfo.DurationPlayed,
				Music_service:              &item.TrackMetadata.AdditionalInfo.MusicService,
				Music_service_name:         &item.TrackMetadata.AdditionalInfo.MusicServiceName,
				Origin_url:                 &item.TrackMetadata.AdditionalInfo.OriginURL,
			},
		},
		Observed_at: time.Now().UTC().Truncate(time.Millisecond).Format("2006-01-02T15:04:05.000Z"),
	}
}

func makeListenRecordFromListenbrainz(item ListenbrainzListenItem) *atfmschema.Listen {
	return &atfmschema.Listen{
		LexiconTypeID: "com.guredora.atfm.listen",
		TrackMetadata: &atfmschema.Listen_TrackMetadata{
			Artist_name:  item.TrackMetadata.ArtistName,
			Track_name:   item.TrackMetadata.TrackName,
			Release_name: &item.TrackMetadata.ReleaseName,
			Additional_info: &atfmschema.Listen_TrackMetadata_Additional_info{
				Artist_mbids:               item.TrackMetadata.AdditionalInfo.ArtistMBIDs,
				Release_group_mbid:         &item.TrackMetadata.AdditionalInfo.ReleaseGroupMBID,
				Release_mbid:               &item.TrackMetadata.AdditionalInfo.ReleaseMBID,
				Recording_mbid:             &item.TrackMetadata.AdditionalInfo.RecordingMBID,
				Track_mbid:                 &item.TrackMetadata.AdditionalInfo.TrackMBID,
				Work_mbids:                 item.TrackMetadata.AdditionalInfo.WorkMBIDs,
				Tracknumber:                &item.TrackMetadata.AdditionalInfo.TrackNumber,
				Isrc:                       &item.TrackMetadata.AdditionalInfo.ISRC,
				Spotify_id:                 &item.TrackMetadata.AdditionalInfo.SpotifyID,
				Tags:                       item.TrackMetadata.AdditionalInfo.Tags,
				Media_player:               &item.TrackMetadata.AdditionalInfo.MediaPlayer,
				Media_player_version:       &item.TrackMetadata.AdditionalInfo.MediaPlayerVersion,
				Submission_client:          &item.TrackMetadata.AdditionalInfo.SubmissionClient,
				Submission_client_version:  &item.TrackMetadata.AdditionalInfo.SubmissionClientVersion,
				Original_submission_client: &item.TrackMetadata.AdditionalInfo.OriginalSubmissionClient,
				Duration:                   item.TrackMetadata.AdditionalInfo.DurationSec,
				Duration_ms:                item.TrackMetadata.AdditionalInfo.DurationMS,
				Duration_played:            item.TrackMetadata.AdditionalInfo.DurationPlayed,
				Music_service:              &item.TrackMetadata.AdditionalInfo.MusicService,
				Music_service_name:         &item.TrackMetadata.AdditionalInfo.MusicServiceName,
				Origin_url:                 &item.TrackMetadata.AdditionalInfo.OriginURL,
			},
		},
		Listened_at: time.Unix(item.ListenedAt, 0).UTC().Truncate(time.Millisecond).Format("2006-01-02T15:04:05.000Z"),
	}
}

func main() {
	app_password, ok := os.LookupEnv("ATP_APP_PASSWORD")
	if !ok {
		fmt.Println("error: ATP_APP_PASSWORD is not set")
		return
	}
	atpHandle, ok := os.LookupEnv("ATP_HANDLE")
	if !ok {
		fmt.Println("error: ATP_HANDLE is not set")
		return
	}
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Logger.SetLevel(log.DEBUG)
	e.Use(middleware.BodyDump(func(c echo.Context, reqBody, resBody []byte) {
		c.Logger().Debugf("req body: %s", string(reqBody))
	}))

	// atProtocol setup
	ctx := context.Background()

	// lookup PDS
	atid, err := syntax.ParseAtIdentifier(atpHandle)
	if err != nil {
		panic(err)
	}

	dir := identity.DefaultDirectory()

	ident, err := dir.Lookup(ctx, *atid)
	if err != nil {
		panic(err)
	}

	pds := ident.PDSEndpoint()
	if pds == "" {
		panic("no PDS endpoint for identity")
	}

	fmt.Println("PDS =", pds)

	cli := &xrpc.Client{Host: pds}
	session, err := atproto.ServerCreateSession(ctx, cli, &atproto.ServerCreateSession_Input{
		Identifier: atpHandle,
		Password:   app_password,
	})
	cli.Auth = &xrpc.AuthInfo{
		AccessJwt:  session.AccessJwt,
		RefreshJwt: session.RefreshJwt,
		Handle:     session.Handle,
		Did:        session.Did,
	}

	e.POST("/submit-listens", func(c echo.Context) error {
		listen := ListenbrainzSubmitRequest{}
		c.Bind(&listen)
		c.Logger().Infof("%v", listen)
		switch listen.ListenType {
		case "playing_now":
			rec := makeNowPlayingRecordFromListenbrainz(listen.Payload[0])
			var updateCid *string
			updateRec, err := atproto.RepoGetRecord(ctx, cli, "", "com.guredora.atfm.nowplaying", *&session.Did, "self")
			c.Logger().Error(err)
			if err == nil && updateRec.Cid != nil {
				updateCid = updateRec.Cid
				c.Logger().Infof("found existing nowplaying record with cid: %s", updateCid)
			}
			res, err := atproto.RepoPutRecord(ctx, cli, &atproto.RepoPutRecord_Input{
				Repo:       session.Did,
				Collection: "com.guredora.atfm.nowplaying",
				Record: &lexutil.LexiconTypeDecoder{
					Val: rec,
				},
				Rkey:       "self",
				SwapRecord: updateCid,
			})
			if err != nil {
				c.Logger().Errorf("error submitting nowplaying record: %v", err)
			}
			c.Logger().Infof("%v", res)
			break
		case "single":
			rec := makeListenRecordFromListenbrainz(listen.Payload[0])
			res, err := atproto.RepoCreateRecord(ctx, cli, &atproto.RepoCreateRecord_Input{
				Repo:       session.Did,
				Collection: "com.guredora.atfm.listen",
				Record: &lexutil.LexiconTypeDecoder{
					Val: rec,
				},
			})
			if err != nil {
				c.Logger().Errorf("error submitting listen record: %v", err)
			}
			c.Logger().Infof("%v", res)
			break
		default:
			break
		}
		return c.JSON(200, map[string]string{
			"status": "ok",
		})
	})
	e.GET("/validate-token", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]any{
			"code":      200,
			"valid":     true,
			"message":   "Token valid.",
			"user_name": "test_user",
		})
	})
	e.Logger.Fatal(e.Start("0.0.0.0:3000"))
}
