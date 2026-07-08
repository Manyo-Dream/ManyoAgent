// Package rag provides retrieval-augmented generation utilities.
package rag

import (
	"strings"
	"unicode/utf8"
)

var defaultSeparators = []string{"\n\n", "\n", "。", "！", "？", "；", ".", "!", "?", ";", " ", ""}

func SplitChunks(text string, chunkSize int, overlap int) []string {
	if chunkSize <= 0 {
		chunkSize = 500
	}
	if overlap < 0 {
		overlap = 0
	}
	if overlap >= chunkSize {
		overlap = chunkSize / 4
	}
	chunks := recursiveSplit(text, defaultSeparators, chunkSize)
	if overlap > 0 && len(chunks) > 1 {
		chunks = applyOverlap(chunks, overlap)
	}
	return chunks
}

func recursiveSplit(text string, separators []string, chunkSize int) []string {
	var finalChunks []string

	sep := separators[len(separators)-1]
	var newSeparators []string
	for i, s := range separators {
		if s == "" {
			sep = s
			newSeparators = nil
			break
		}
		if strings.Contains(text, s) {
			sep = s
			newSeparators = separators[i+1:]
			break
		}
	}

	var pieces []string
	if sep == "" {
		runes := []rune(text)
		for _, r := range runes {
			pieces = append(pieces, string(r))
		}
	} else {
		pieces = strings.Split(text, sep)
	}

	var goodPieces []string
	for _, p := range pieces {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if utf8.RuneCountInString(p) < chunkSize {
			goodPieces = append(goodPieces, p)
		} else {
			if len(goodPieces) > 0 {
				merged := mergePieces(goodPieces, sep, chunkSize)
				finalChunks = append(finalChunks, merged...)
				goodPieces = nil
			}
			if len(newSeparators) == 0 {
				finalChunks = append(finalChunks, p)
			} else {
				subChunks := recursiveSplit(p, newSeparators, chunkSize)
				finalChunks = append(finalChunks, subChunks...)
			}
		}
	}
	if len(goodPieces) > 0 {
		merged := mergePieces(goodPieces, sep, chunkSize)
		finalChunks = append(finalChunks, merged...)
	}

	return finalChunks
}

func mergePieces(pieces []string, sep string, chunkSize int) []string {
	var chunks []string
	var current []string
	currentLen := 0
	sepLen := utf8.RuneCountInString(sep)

	for _, p := range pieces {
		pLen := utf8.RuneCountInString(p)
		addLen := pLen
		if len(current) > 0 {
			addLen += sepLen
		}
		if currentLen+addLen > chunkSize && len(current) > 0 {
			chunks = append(chunks, strings.Join(current, sep))
			current = nil
			currentLen = 0
		}
		current = append(current, p)
		currentLen += addLen
	}
	if len(current) > 0 {
		chunks = append(chunks, strings.Join(current, sep))
	}
	return chunks
}

func applyOverlap(chunks []string, overlap int) []string {
	result := make([]string, len(chunks))
	result[0] = chunks[0]
	for i := 1; i < len(chunks); i++ {
		prevRunes := []rune(chunks[i-1])
		tailLen := min(overlap, len(prevRunes))
		tail := string(prevRunes[len(prevRunes)-tailLen:])
		result[i] = tail + chunks[i]
	}
	return result
}
