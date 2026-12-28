terraform {
  required_providers {
    aws = {
      source = "hashicorp/aws"
    }
  }
}

provider "aws" {
  region = "eu-west-3"
}

data "aws_ami" "ubuntu" {
  most_recent = true
  owners      = ["099720109477"]

  filter {
    name   = "name"
    values = ["ubuntu/images/hvm-ssd-gp3/ubuntu-noble-24.04-amd64-server-*"]
  }
}


resource "aws_key_pair" "mac" {
  key_name   = "mac"
  public_key = file("~/.ssh/vps_karl.pub")
}


resource "aws_security_group" "upmon" {
  name = "upmon"

  ingress {
    from_port   = 22
    to_port     = 22
    protocol    = "tcp"
    cidr_blocks = ["${var.mon_ip}/32"]
  }

  egress {
    from_port   = 0
    to_port     = 0
    protocol    = "-1"
    cidr_blocks = ["0.0.0.0/0"]
  }
}


resource "aws_instance" "upmon" {
  ami                    = data.aws_ami.ubuntu.id
  instance_type          = "t3.micro"
  key_name               = aws_key_pair.mac.key_name
  vpc_security_group_ids = [aws_security_group.upmon.id]

  instance_initiated_shutdown_behavior = "terminate"
  user_data                            = <<-EOF
    #!/bin/bash
    shutdown -h +240
  EOF

  tags = { Name = "upmon" }
}

output "ip" {
  value = aws_instance.upmon.public_ip
}

variable "mon_ip" {
  type = string
}
