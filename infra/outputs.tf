output "url" {
  description = "Public address of the site."
  value       = "https://${aws_cloudfront_distribution.web.domain_name}"
}

output "ssh_host" {
  description = "SSH destination used by cmd/deploy."
  value       = "ec2-user@${aws_eip.web.public_ip}"
}

output "dictionary" {
  description = "What each AWS resource is for."
  value = merge({
    "Server"                  = aws_instance.web.id
    "Server disk"             = aws_instance.web.root_block_device[0].volume_id
    "Server public IP"        = "${aws_eip.web.id} (${aws_eip.web.public_ip})"
    "Server firewall"         = "${aws_security_group.web.id} (${aws_security_group.web.name})"
    "SSH key"                 = "${aws_key_pair.admin.key_pair_id} (${aws_key_pair.admin.key_name})"
    "CDN"                     = "${aws_cloudfront_distribution.web.id} (${aws_cloudfront_distribution.web.comment})"
    "CDN cache rules"         = "${aws_cloudfront_cache_policy.web.id} (${aws_cloudfront_cache_policy.web.name})"
    "Network"                 = aws_vpc.main.id
    "Network subnet"          = aws_subnet.public.id
    "Network internet access" = aws_internet_gateway.main.id
    "Network routes"          = aws_route_table.public.id
    }, var.additional_ssh_cidr == null ? {} : {
    "Additional SSH rule" = aws_vpc_security_group_ingress_rule.ssh_additional[0].id
  })
}
