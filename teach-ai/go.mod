module github.com/22peacemaker/teach/teach-ai

go 1.26.3

replace github.com/22peacemaker/teach/teach-core => ../teach-core

replace github.com/tcpipuk/llama-go => ./bindings/llama-go

require github.com/tcpipuk/llama-go v0.0.0-00010101000000-000000000000
