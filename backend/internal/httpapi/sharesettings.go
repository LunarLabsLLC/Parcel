package httpapi

import (
	"net/http"

	"github.com/LunarLabsLLC/Parcel/backend/internal/httpapi/transport"
	"github.com/LunarLabsLLC/Parcel/backend/internal/shares/settings"
)

func (s *Server) getShareSettings(rq *transport.Request) error {
	view, err := s.ShareSettings.Read(rq.Context(), rq.Grant)
	if err != nil {
		return err
	}
	if key := rq.Principal.APIKey; key != nil {
		view.Effective = view.Effective.ForKey((*settings.Lifetime)(key.ShareLifetime))
		view.Sources = view.Effective.Sources
	}
	return rq.JSON(http.StatusOK, view)
}

func (s *Server) updateShareSettings(rq *transport.Request) error {
	in, err := transport.Decode[struct {
		DefaultBucketID     transport.Optional[string]               `json:"default_bucket_id"`
		DefaultExpiry       transport.Optional[settings.Lifetime]    `json:"default_expires_in_seconds"`
		MaxExpiry           transport.Optional[settings.Lifetime]    `json:"max_expires_in_seconds"`
		Visibility          transport.Optional[settings.Visibility]  `json:"visibility"`
		RequirePassword     transport.Optional[bool]                 `json:"require_password"`
		Naming              transport.Optional[settings.Naming]      `json:"naming"`
		Folder              transport.Optional[string]               `json:"folder"`
		DatePattern         transport.Optional[settings.DatePattern] `json:"date_pattern"`
		ProjectsMayOverride transport.Optional[bool]                 `json:"projects_may_override"`
		MembersMayOverride  transport.Optional[bool]                 `json:"members_may_override"`
		RevocableOnly       transport.Optional[bool]                 `json:"require_revocable_links"`
		ShareAttachedFiles  transport.Optional[bool]                 `json:"share_attached_files"`
	}](rq)
	if err != nil {
		return err
	}
	view, err := s.ShareSettings.Update(rq.Context(), rq.Grant, func(to *settings.Settings) {
		in.DefaultBucketID.Into(&to.DefaultBucketID)
		in.DefaultExpiry.Into(&to.DefaultExpiry)
		in.MaxExpiry.Into(&to.MaxExpiry)
		in.Visibility.Into(&to.Visibility)
		in.RequirePassword.Into(&to.RequirePassword)
		in.Naming.Into(&to.Naming)
		in.Folder.Into(&to.Folder)
		in.DatePattern.Into(&to.DatePattern)
		in.ProjectsMayOverride.Into(&to.ProjectsMayOverride)
		in.MembersMayOverride.Into(&to.MembersMayOverride)
		in.RevocableOnly.Into(&to.RevocableOnly)
		in.ShareAttachedFiles.Into(&to.ShareAttachedFiles)
	})
	if err != nil {
		return err
	}
	return rq.JSON(http.StatusOK, view)
}
