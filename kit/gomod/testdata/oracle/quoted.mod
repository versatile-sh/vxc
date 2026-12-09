module "example.com/quoted"

go 1.21

require "example.com/\x61" "v1.0.0"

replace "example.com/a" => "./a b"

replace example.com/z "v1.0.0" => "example.com/zz" "v1.1"

retract "v1.0"

tool "example.com/t"

ignore "./with space"
