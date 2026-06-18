pull_request_template:
  - type: markdown
    attributes:
      value: |
        ## Summary
        <!-- What does this PR change and why? -->

        ## Test plan
        - [ ] `make go-test`
        - [ ] `make rust-test` (if Rust touched)
        - [ ] Manual check (describe)
