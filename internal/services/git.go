package services

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	githttp "github.com/go-git/go-git/v5/plumbing/transport/http"
	"github.com/golang-jwt/jwt/v5"
	"github.com/plate-platform/origin-api/internal/config"
)

// GitService handles Git operations for GitOps automation
type GitService struct {
	config             *config.Config
	workDir            string
	installationToken  string
	tokenExpiry        time.Time
	tokenMutex         sync.RWMutex
}

// NewGitService creates a new GitService instance
func NewGitService(cfg *config.Config) *GitService {
	return &GitService{
		config:  cfg,
		workDir: cfg.WorkDir,
	}
}

// getAuth returns the appropriate authentication method
func (g *GitService) getAuth() (*githttp.BasicAuth, error) {
	if g.config.UseGitHubApp() {
		token, err := g.getInstallationToken()
		if err != nil {
			return nil, fmt.Errorf("failed to get installation token: %w", err)
		}
		return &githttp.BasicAuth{
			Username: "x-access-token",
			Password: token,
		}, nil
	}

	// Fallback to personal access token
	if g.config.GitHub.Token != "" {
		return &githttp.BasicAuth{
			Username: g.config.GitHub.Username,
			Password: g.config.GitHub.Token,
		}, nil
	}

	return nil, nil
}

// getInstallationToken gets or refreshes the GitHub App installation access token
func (g *GitService) getInstallationToken() (string, error) {
	g.tokenMutex.RLock()
	if g.installationToken != "" && time.Now().Before(g.tokenExpiry.Add(-5*time.Minute)) {
		token := g.installationToken
		g.tokenMutex.RUnlock()
		return token, nil
	}
	g.tokenMutex.RUnlock()

	g.tokenMutex.Lock()
	defer g.tokenMutex.Unlock()

	// Double-check after acquiring write lock
	if g.installationToken != "" && time.Now().Before(g.tokenExpiry.Add(-5*time.Minute)) {
		return g.installationToken, nil
	}

	// Generate JWT for GitHub App
	jwtToken, err := g.generateAppJWT()
	if err != nil {
		return "", fmt.Errorf("failed to generate app JWT: %w", err)
	}

	// Exchange JWT for installation access token
	token, expiry, err := g.exchangeJWTForInstallationToken(jwtToken)
	if err != nil {
		return "", fmt.Errorf("failed to get installation token: %w", err)
	}

	g.installationToken = token
	g.tokenExpiry = expiry

	return token, nil
}

// generateAppJWT generates a JWT signed with the GitHub App private key
func (g *GitService) generateAppJWT() (string, error) {
	// Read private key
	keyData, err := os.ReadFile(g.config.GitHubApp.PrivateKeyPath)
	if err != nil {
		return "", fmt.Errorf("failed to read private key: %w", err)
	}

	// Parse PEM block
	block, _ := pem.Decode(keyData)
	if block == nil {
		return "", fmt.Errorf("failed to decode PEM block")
	}

	// Parse private key
	var privateKey *rsa.PrivateKey
	key, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		// Try PKCS8
		pkcs8Key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
		if err != nil {
			return "", fmt.Errorf("failed to parse private key: %w", err)
		}
		var ok bool
		privateKey, ok = pkcs8Key.(*rsa.PrivateKey)
		if !ok {
			return "", fmt.Errorf("private key is not RSA")
		}
	} else {
		privateKey = key
	}

	// Create JWT claims
	now := time.Now()
	claims := jwt.MapClaims{
		"iat": now.Add(-60 * time.Second).Unix(), // Issued 60 seconds ago to handle clock skew
		"exp": now.Add(10 * time.Minute).Unix(),  // Expires in 10 minutes (max allowed)
		"iss": g.config.GitHubApp.AppID,
	}

	// Create and sign token
	token := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	signedToken, err := token.SignedString(privateKey)
	if err != nil {
		return "", fmt.Errorf("failed to sign JWT: %w", err)
	}

	return signedToken, nil
}

// exchangeJWTForInstallationToken exchanges the App JWT for an installation access token
func (g *GitService) exchangeJWTForInstallationToken(jwtToken string) (string, time.Time, error) {
	url := fmt.Sprintf("https://api.github.com/app/installations/%s/access_tokens", g.config.GitHubApp.InstallationID)

	req, err := http.NewRequest("POST", url, nil)
	if err != nil {
		return "", time.Time{}, err
	}

	req.Header.Set("Authorization", "Bearer "+jwtToken)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("failed to request installation token: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != 201 {
		return "", time.Time{}, fmt.Errorf("failed to get installation token: %s (status %d)", string(body), resp.StatusCode)
	}

	var tokenResponse struct {
		Token     string    `json:"token"`
		ExpiresAt time.Time `json:"expires_at"`
	}

	if err := json.Unmarshal(body, &tokenResponse); err != nil {
		return "", time.Time{}, fmt.Errorf("failed to parse response: %w", err)
	}

	return tokenResponse.Token, tokenResponse.ExpiresAt, nil
}

// CloneOrPull clones a repository or pulls if it already exists
func (g *GitService) CloneOrPull(repoURL, branch string) (string, error) {
	// Create a unique directory for this repo
	repoDir := filepath.Join(g.workDir, sanitizeRepoName(repoURL))

	// Check if directory exists
	if _, err := os.Stat(repoDir); os.IsNotExist(err) {
		// Clone the repository
		return g.clone(repoURL, branch, repoDir)
	}

	// Pull latest changes
	return g.pull(repoDir, branch)
}

// CloneToTemp clones a repository to a temporary directory
// Returns the temp directory path - caller is responsible for cleanup
func (g *GitService) CloneToTemp(repoURL, branch string) (string, error) {
	// Create a unique temp directory
	tempDir, err := os.MkdirTemp("", "plate-gitops-*")
	if err != nil {
		return "", fmt.Errorf("failed to create temp directory: %w", err)
	}

	cloneOpts := &git.CloneOptions{
		URL:           repoURL,
		ReferenceName: plumbing.NewBranchReferenceName(branch),
		SingleBranch:  true,
	}

	// Get authentication
	auth, err := g.getAuth()
	if err != nil {
		os.RemoveAll(tempDir)
		return "", fmt.Errorf("failed to get auth: %w", err)
	}
	if auth != nil {
		cloneOpts.Auth = auth
	}

	_, err = git.PlainClone(tempDir, false, cloneOpts)
	if err != nil {
		os.RemoveAll(tempDir)
		return "", fmt.Errorf("failed to clone repository: %w", err)
	}

	return tempDir, nil
}

// Cleanup removes the specified directory
func (g *GitService) Cleanup(dir string) {
	os.RemoveAll(dir)
}

// clone clones a repository to the specified directory
func (g *GitService) clone(repoURL, branch, repoDir string) (string, error) {
	// Ensure parent directory exists
	if err := os.MkdirAll(filepath.Dir(repoDir), 0755); err != nil {
		return "", fmt.Errorf("failed to create work directory: %w", err)
	}

	cloneOpts := &git.CloneOptions{
		URL:           repoURL,
		ReferenceName: plumbing.NewBranchReferenceName(branch),
		SingleBranch:  true,
		Depth:         1,
	}

	// Get authentication
	auth, err := g.getAuth()
	if err != nil {
		return "", fmt.Errorf("failed to get auth: %w", err)
	}
	if auth != nil {
		cloneOpts.Auth = auth
	}

	_, err = git.PlainClone(repoDir, false, cloneOpts)
	if err != nil {
		return "", fmt.Errorf("failed to clone repository: %w", err)
	}

	return repoDir, nil
}

// pull pulls the latest changes from the repository
func (g *GitService) pull(repoDir, branch string) (string, error) {
	repo, err := git.PlainOpen(repoDir)
	if err != nil {
		// If repo is corrupted, remove and re-clone
		os.RemoveAll(repoDir)
		return "", fmt.Errorf("failed to open repository: %w", err)
	}

	worktree, err := repo.Worktree()
	if err != nil {
		return "", fmt.Errorf("failed to get worktree: %w", err)
	}

	pullOpts := &git.PullOptions{
		RemoteName:    "origin",
		ReferenceName: plumbing.NewBranchReferenceName(branch),
	}

	// Get authentication
	auth, err := g.getAuth()
	if err != nil {
		return "", fmt.Errorf("failed to get auth: %w", err)
	}
	if auth != nil {
		pullOpts.Auth = auth
	}

	err = worktree.Pull(pullOpts)
	if err != nil && err != git.NoErrAlreadyUpToDate {
		return "", fmt.Errorf("failed to pull repository: %w", err)
	}

	return repoDir, nil
}

// CommitAndPush commits changes and pushes to remote
func (g *GitService) CommitAndPush(repoDir, message string, files []string) error {
	repo, err := git.PlainOpen(repoDir)
	if err != nil {
		return fmt.Errorf("failed to open repository: %w", err)
	}

	worktree, err := repo.Worktree()
	if err != nil {
		return fmt.Errorf("failed to get worktree: %w", err)
	}

	// Add files to staging
	for _, file := range files {
		relPath, err := filepath.Rel(repoDir, file)
		if err != nil {
			relPath = file
		}
		if _, err := worktree.Add(relPath); err != nil {
			return fmt.Errorf("failed to add file %s: %w", file, err)
		}
	}

	// Determine author info
	authorName := g.config.GitHub.Username
	authorEmail := g.config.GitHub.Email
	if g.config.UseGitHubApp() {
		authorName = "plate-bot[bot]"
		authorEmail = g.config.GitHubApp.AppID + "+plate-bot[bot]@users.noreply.github.com"
	}

	// Create commit
	commitOpts := &git.CommitOptions{
		Author: &object.Signature{
			Name:  authorName,
			Email: authorEmail,
			When:  time.Now(),
		},
	}

	_, err = worktree.Commit(message, commitOpts)
	if err != nil {
		return fmt.Errorf("failed to commit: %w", err)
	}

	// Get authentication
	auth, err := g.getAuth()
	if err != nil {
		return fmt.Errorf("failed to get auth: %w", err)
	}

	// Push to remote
	pushOpts := &git.PushOptions{}
	if auth != nil {
		pushOpts.Auth = auth
	}

	err = repo.Push(pushOpts)
	if err != nil && err != git.NoErrAlreadyUpToDate {
		return fmt.Errorf("failed to push: %w", err)
	}

	return nil
}

// DeleteFile deletes a file or directory, commits, and pushes
func (g *GitService) DeleteFile(repoDir, filePath, message string) error {
	repo, err := git.PlainOpen(repoDir)
	if err != nil {
		return fmt.Errorf("failed to open repository: %w", err)
	}

	worktree, err := repo.Worktree()
	if err != nil {
		return fmt.Errorf("failed to get worktree: %w", err)
	}

	// Remove file/directory from filesystem
	fullPath := filepath.Join(repoDir, filePath)
	
	// Check if path exists
	info, err := os.Stat(fullPath)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("path does not exist: %s", filePath)
		}
		return fmt.Errorf("failed to stat path: %w", err)
	}

	// Use RemoveAll for directories, Remove for files
	if info.IsDir() {
		if err := os.RemoveAll(fullPath); err != nil {
			return fmt.Errorf("failed to delete directory: %w", err)
		}
		// For directories, we need to stage the deletion with Add (glob pattern)
		if _, err := worktree.Add(filePath); err != nil {
			// Try alternative: stage all changes
			if _, err := worktree.Add("."); err != nil {
				return fmt.Errorf("failed to stage deletion: %w", err)
			}
		}
	} else {
		if err := os.Remove(fullPath); err != nil {
			return fmt.Errorf("failed to delete file: %w", err)
		}
		// Stage the deletion
		if _, err := worktree.Remove(filePath); err != nil {
			return fmt.Errorf("failed to stage deletion: %w", err)
		}
	}

	// Commit and push
	return g.CommitAndPush(repoDir, message, nil)
}

// sanitizeRepoName creates a safe directory name from a repo URL
func sanitizeRepoName(repoURL string) string {
	// Extract repo name from URL
	name := filepath.Base(repoURL)
	if filepath.Ext(name) == ".git" {
		name = name[:len(name)-4]
	}
	return name
}
