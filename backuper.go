package main

import (
	"bufio"
	"encoding/json"
	"os"

	"github.com/crisp-im/go-crisp-api/crisp/v3"
	"github.com/rs/zerolog/log"
)

type Website struct {
	ID     string
	client *crisp.Client
	Domain string
}

func (w *Website) backup() {
	// Create backups directory if it doesn't exist
	err := os.MkdirAll("backups", 0755)
	if err != nil {
		log.Error().Err(err).Msg("Failed to create backups directory")
		return
	}

	website, _, err := w.client.Website.GetWebsite(w.ID)
	if err != nil {
		log.Error().Err(err).Msg("Failed to get website")
		return
	}
	log.Info().Interface("WebsiteID", website).Msg("Found website")
	w.Domain = *website.Domain

	// Create website-specific directory inside backups
	websiteDir := "backups/" + *website.Domain
	err = os.MkdirAll(websiteDir, 0755)
	if err != nil {
		log.Error().Err(err).Msg("Failed to create website directory")
		return
	}

	log.Info().Str("domain", w.Domain).Msg("Backing up website")

	conversations, _, err := w.client.Website.ListConversations(w.ID, 1)

	if err != nil {
		log.Fatal().Err(err).Msg("Failed to list conversations")
	}

	for _, c := range *conversations {
		w.backupConversation(&c)
	}
}

func (w *Website) backupConversation(conversation *crisp.Conversation) {
	//log.Info().Interface("Conversation", conversation).Msg("Backing up conversation")

	conversationFile := "backups/" + w.Domain + "/" + *conversation.SessionID + ".jsonl"

	// Check if exists
	_, err := os.Stat(conversationFile)
	if err == nil {
		//log.Info().Str("Conversation", *conversation.SessionID).Msg("Conversation already exists")

		file, err := os.Open(conversationFile)
		if err != nil {
			log.Error().Err(err).Msg("Failed to open conversation file")
			return
		}
		defer file.Close()

		// Read first line using bufio.ReadLine
		reader := bufio.NewReader(file)
		firstLine, _, err := reader.ReadLine()
		if err != nil {
			log.Error().Err(err).Msg("Failed to read first line")
			return
		}

		// Decode conversation JSON
		var existingConversation crisp.Conversation
		err = json.Unmarshal(firstLine, &existingConversation)
		if err != nil {
			log.Error().Err(err).Msg("Failed to decode existing conversation JSON")
			return
		}

		// Compare timestamps to determine if update is needed
		if existingConversation.UpdatedAt != nil && conversation.UpdatedAt != nil {
			if *existingConversation.UpdatedAt >= *conversation.UpdatedAt {
				log.Info().Str("Conversation", *conversation.SessionID).Msg("Conversation is up to date")
				return
			} else {
				log.Info().Str("Conversation", *conversation.SessionID).Msg("Conversation needs to be updated")
			}
		}
	}

	messages, _, err := w.client.Website.GetMessagesInConversationLast(w.ID, *conversation.SessionID)
	if err != nil {
		log.Error().Err(err).Msg("Failed to list messages")
		return
	}

	// Marshal messages to JSON
	messagesJSON, err := json.Marshal(messages)
	if err != nil {
		log.Error().Err(err).Msg("Failed to marshal messages to JSON")
		return
	}

	// Check if file existed (we already checked above)
	_, fileExists := os.Stat(conversationFile)

	if fileExists == nil {
		// File exists - update second line with messages
		w.updateMessagesInFile(conversationFile, messagesJSON)
	} else {
		// File doesn't exist - create new file with conversation and messages
		w.createNewConversationFile(conversationFile, conversation, messagesJSON)
	}
}

func (w *Website) updateMessagesInFile(conversationFile string, messagesJSON []byte) {
	// Read first line only
	file, err := os.Open(conversationFile)
	if err != nil {
		log.Error().Err(err).Msg("Failed to open conversation file for update")
		return
	}
	defer file.Close()

	reader := bufio.NewReader(file)
	firstLine, _, err := reader.ReadLine()
	if err != nil {
		log.Error().Err(err).Msg("Failed to read first line")
		return
	}

	// Write both lines back
	lines := []string{
		string(firstLine),
		string(messagesJSON),
	}
	w.writeLinesToFile(conversationFile, lines)
}

func (w *Website) createNewConversationFile(conversationFile string, conversation *crisp.Conversation, messagesJSON []byte) {
	// Marshal conversation to JSON
	conversationJSON, err := json.Marshal(conversation)
	if err != nil {
		log.Error().Err(err).Msg("Failed to marshal conversation to JSON")
		return
	}

	// Create lines array
	lines := []string{
		string(conversationJSON),
		string(messagesJSON),
	}

	// Write to file
	w.writeLinesToFile(conversationFile, lines)
}

func (w *Website) writeLinesToFile(filename string, lines []string) {
	file, err := os.Create(filename)
	if err != nil {
		log.Error().Err(err).Msg("Failed to create conversation file")
		return
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	for _, line := range lines {
		_, err := writer.WriteString(line + "\n")
		if err != nil {
			log.Error().Err(err).Msg("Failed to write line to file")
			return
		}
	}
	writer.Flush()

	log.Info().Str("file", filename).Msg("Successfully saved conversation")
}
