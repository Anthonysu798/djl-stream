package handlers

import "net/http"

func (s *ServerInterfaceImpl) GetRecordings(w http.ResponseWriter, r *http.Request) {
	s.h.middleware.RequireAdminAuth(s.h.admin.GetRecordings)(w, r)
}

func (s *ServerInterfaceImpl) GetRecordingsOptions(w http.ResponseWriter, r *http.Request) {
	s.h.middleware.RequireAdminAuth(s.h.admin.GetRecordings)(w, r)
}

func (s *ServerInterfaceImpl) DownloadRecording(w http.ResponseWriter, r *http.Request, id string) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.admin.DownloadRecording(w, r, id)
	})(w, r)
}

func (s *ServerInterfaceImpl) DeleteRecording(w http.ResponseWriter, r *http.Request, id string) {
	s.h.middleware.RequireAdminAuth(func(w http.ResponseWriter, r *http.Request) {
		s.h.admin.DeleteRecording(w, r, id)
	})(w, r)
}

func (s *ServerInterfaceImpl) RecordingOptions(w http.ResponseWriter, r *http.Request, _ string) {
	s.GetRecordingsOptions(w, r)
}

func (s *ServerInterfaceImpl) SetRecordingsEnabled(w http.ResponseWriter, r *http.Request) {
	s.h.middleware.RequireAdminAuth(s.h.admin.SetRecordingsEnabled)(w, r)
}

func (s *ServerInterfaceImpl) SetRecordingsEnabledOptions(w http.ResponseWriter, r *http.Request) {
	s.h.middleware.RequireAdminAuth(s.h.admin.SetRecordingsEnabled)(w, r)
}

func (s *ServerInterfaceImpl) SetRecordingsLimit(w http.ResponseWriter, r *http.Request) {
	s.h.middleware.RequireAdminAuth(s.h.admin.SetRecordingsLimit)(w, r)
}

func (s *ServerInterfaceImpl) SetRecordingsLimitOptions(w http.ResponseWriter, r *http.Request) {
	s.h.middleware.RequireAdminAuth(s.h.admin.SetRecordingsLimit)(w, r)
}
