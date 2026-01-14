package domain

import "sync"

type GroupStateType struct {
	mu           sync.Mutex
	isPhotoGroup bool
	memeGroup    []string
}

var GroupState = GroupStateType{
	isPhotoGroup: false,
	memeGroup:    []string{},
}

var IsGroupMode = false

func OpenGroup() ([]string, bool) {
	if IsGroupMode && len(GroupState.memeGroup) > 0 {
		var oldGroup = GroupState.memeGroup
		var oldIsPhoto = GroupState.isPhotoGroup

		GroupState.memeGroup = []string{}

		return oldGroup, oldIsPhoto
	}

	IsGroupMode = true
	return []string{}, false
}

func AddToGroup(fileId string, isPhoto bool) ([]string, bool) {
	GroupState.mu.Lock()
	defer GroupState.mu.Unlock()

	if IsGroupMode && isPhoto != GroupState.isPhotoGroup && len(GroupState.memeGroup) > 0 {
		var oldGroup = GroupState.memeGroup
		var oldIsPhoto = GroupState.isPhotoGroup

		GroupState.isPhotoGroup = isPhoto
		GroupState.memeGroup = []string{}
		GroupState.memeGroup = append(GroupState.memeGroup, fileId)

		return oldGroup, oldIsPhoto
	}

	IsGroupMode = true
	GroupState.isPhotoGroup = isPhoto
	GroupState.memeGroup = []string{}
	GroupState.memeGroup = append(GroupState.memeGroup, fileId)

	return []string{}, false
}

func CloseGroup() ([]string, bool) {
	GroupState.mu.Lock()
	defer GroupState.mu.Unlock()

	if IsGroupMode && len(GroupState.memeGroup) > 0 {
		IsGroupMode = false
		GroupState.memeGroup = []string{}
		return GroupState.memeGroup, GroupState.isPhotoGroup
	}

	return []string{}, false
}
