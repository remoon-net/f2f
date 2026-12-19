package main

import (
	"remoon.net/f2f/internal/mobileui"
	"remoon.net/f2f/internal/store"
)

func loadMobileEntries(st *store.Store, port int) ([]mobileui.Entry, error) {
	friends, err := st.ListFriends()
	if err != nil {
		return nil, err
	}
	services, err := st.ListEnabledServices()
	if err != nil {
		return nil, err
	}
	return mobileui.BuildEntries(friends, services, port), nil
}
