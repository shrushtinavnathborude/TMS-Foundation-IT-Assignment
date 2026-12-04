Mattermost Security Patching – Go Backend

About the Project

As part of the TMS Foundation Information Technology assignment, I worked on a small Go-based backend application to understand some common security issues that can occur in messaging platforms.

The application is designed to demonstrate basic features such as user authentication, private channel access, file uploading, and file downloading.

While working on this project, I focused on two security vulnerabilities: Insecure Direct Object Reference (IDOR) and Path Traversal. I also worked on implementing solutions and writing test cases to check whether the application handles these situations correctly.

Technologies Used

- Go (Golang)
- Go HTTP package
- Go testing package
- GitHub Codespaces

Security Issues and Their Solutions

1. Insecure Direct Object Reference (IDOR)

IDOR is a security issue that occurs when an application does not properly check whether a user has permission to access a particular resource.

For example, a user who is not a member of a private channel should not be able to download files shared in that channel.

How I addressed it:

I added a channel membership verification step before allowing a file download. The application checks whether the logged-in user belongs to the channel associated with the requested file. If the user is not a member, access is denied.

2. Path Traversal

Path Traversal occurs when someone tries to access files outside the application's intended storage location by manipulating a filename or file path.

How I addressed it:

I added filename validation to reject unsafe filenames and prevent attempts to access files outside the intended upload directory.

Project Features

- Basic user authentication using tokens.
- Private channel membership verification.
- File download with access control.
- File upload with filename validation.
- Automated security test cases.

Testing

I created a separate Go test file to check the application's security features.

The test cases cover:

1. Successful file download by an authorized user.
2. Rejection of file downloads by unauthorized users.
3. Rejection of requests with invalid authentication tokens.
4. Acceptance of valid filenames.
5. Rejection of unsafe filenames.

What I Learned

While completing this task, I understood how important security checks are in backend applications. I learned that simply checking whether a user is logged in is not enough; the application must also verify what resources that user is allowed to access.

I also gained practical experience with Go, HTTP request handling, input validation, and writing automated test cases.

Conclusion

This project helped me understand how common security vulnerabilities can affect real-world applications. By implementing access control and filename validation, I explored practical ways to make backend applications more secure.

The main learning outcome was understanding the importance of identifying the root cause of a vulnerability rather than simply fixing its visible symptoms.