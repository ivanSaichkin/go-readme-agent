---

go-readme-agent
===============

A Go CLI tool that generates a comprehensive README file based on your project's structure.

Features
--------

* Automatically generates a README file based on your project's structure and dependencies
* Supports various formats, including Markdown and JSON
* Includes a variety of useful sections, such as installation instructions, usage examples, and contributing guidelines
* Customizable to fit your needs

Installation Instructions
-------------------------

1. Install Go on your system if not already installed.
2. Clone the repository to your local machine using `git clone https://github.com/ivanSaichkin/go-readme-agent.git`.
3. Navigate into the cloned directory using `cd go-readme-agent` in your terminal.
4. Install dependencies by running `go get -u ./...` command.
5. Run the program by executing the following command: `go run .`

Usage Examples
--------------

1. Generate a README file for your project by running the command `go-readme-agent generate` in your terminal.
2. Customize the generated README file to fit your needs.
3. To view the help menu, run the following command: `go-readme-agent --help`.

Configuration (if applicable)
------------------------------

* There are no configuration options for this tool at the moment.

Project Structure
-----------------

The project structure is based on the Go standard library and uses the following file names and directories:
```
README.md
cmd/agent/main.go
go.mod
go.sum
internal/delivery/cli/handler.go
internal/domain/models.go
internal/infrastructure/file_scanner.go
internal/infrastructure/ollama_client.go
internal/service/readme_service.go
```
Contributing Guidelines
-----------------------

* If you find any issues or have ideas for improvement, feel free to open a pull request with your suggestions.

License
-------

This project is licensed under the MIT License - see the [LICENSE](https://github.com/ivanSaichkin/go-readme-agent/blob/master/LICENSE) file for details.

Acknowledgments
---------------

* Inspired by the README.md files of other Go projects.