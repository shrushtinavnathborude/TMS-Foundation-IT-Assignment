package main

import (
	"fmt"
		"net/http"
			"os"
				"path/filepath"
					"strings"
					)

					type File struct {
						ID        string
							ChannelID string
								Name      string
								}

								var files = map[string]File{
									"file1": {
											ID:        "file1",
													ChannelID: "private1",
															Name:      "sample.txt",
																},
																}

																var members = map[string][]string{
																	"private1": {"user1"},
																	}

																	func getUser(r *http.Request) string {
																		token := strings.TrimPrefix(
																				r.Header.Get("Authorization"), "Bearer ")

																					if token == "token-user1" {
																							return "user1"
																								}

																									if token == "token-user2" {
																											return "user2"
																												}

																													return ""
																													}

																													func downloadFile(w http.ResponseWriter, r *http.Request) {

																														user := getUser(r)

																															if user == "" {
																																	http.Error(w, "Unauthorized", 401)
																																			return
																																				}

																																					id := strings.TrimPrefix(r.URL.Path,
																																							"/api/v4/files/")

																																								file, ok := files[id]

																																									if !ok {
																																											http.Error(w, "File not found", 404)
																																													return
																																														}

																																															allowed := false

																																																for _, member := range members[file.ChannelID] {
																																																		if member == user {
																																																					allowed = true
																																																								break
																																																										}
																																																											}

																																																												if !allowed {
																																																														http.Error(w, "Access denied", 403)
																																																																return
																																																																	}

																																																																		fmt.Fprintln(w, "File downloaded successfully")
																																																																		}

																																																																		func safeFilename(name string) bool {

																																																																			if name == "" || name != filepath.Base(name) {
																																																																					return false
																																																																						}

																																																																							if strings.Contains(name, "..") {
																																																																									return false
																																																																										}

																																																																											return true
																																																																											}

																																																																											func uploadFile(w http.ResponseWriter, r *http.Request) {

																																																																												if getUser(r) == "" {
																																																																														http.Error(w, "Unauthorized", 401)
																																																																																return
																																																																																	}

																																																																																		name := r.URL.Query().Get("filename")

																																																																																			if !safeFilename(name) {
																																																																																					http.Error(w, "Invalid filename", 400)
																																																																																							return
																																																																																								}

																																																																																									err := os.MkdirAll("uploads", 0755)

																																																																																										if err != nil {
																																																																																												http.Error(w, "Storage error", 500)
																																																																																														return
																																																																																															}

																																																																																																filePath := filepath.Join("uploads", filepath.Base(name))

																																																																																																	err = os.WriteFile(filePath, []byte("Sample file"), 0644)

																																																																																																		if err != nil {
																																																																																																				http.Error(w, "Upload failed", 500)
																																																																																																						return
																																																																																																							}

																																																																																																								fmt.Fprintln(w, "File uploaded successfully")
																																																																																																								}

																																																																																																								func main() {

																																																																																																									http.HandleFunc("/api/v4/files/",
																																																																																																											downloadFile)

																																																																																																												http.HandleFunc("/api/v4/upload",
																																																																																																														uploadFile)

																																																																																																															fmt.Println("Server running on port 8080")

																																																																																																																http.ListenAndServe(":8080", nil)
																																																																																																																}