
2. Open Terminal in root
3. Enable Tmux mode

```
cat > ~/.claude/settings.json << 'EOF'
{
    "env": {
        "CLAUDE_CODE_EXPERIMENTAL_AGENT_TEAMS": "1"
    },
    "preferences": {
        "tmuxSplitPanes": true
    }
}
EOF
```

4. TMUX section

```
tmux new-session -s claude-work
```